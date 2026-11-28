package bookings

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	bookingstore "github.com/stodulski/vibe-server/internal/bookings/store"
	"github.com/stodulski/vibe-server/internal/booklink"
	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/notifications"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
	"github.com/stodulski/vibe-server/internal/platform/sentryx"
	"github.com/stodulski/vibe-server/internal/pricing"
	"github.com/stodulski/vibe-server/internal/slots"
	"github.com/stodulski/vibe-server/internal/timezone"
	"github.com/stodulski/vibe-server/internal/validator"
)

// Service holds this module's rules: which hours may be sold and to whom, what
// a cancellation does about the client's money, and how a booking moves through
// its states. Every store call, every audit entry and every notification of the
// booking domain goes through it.
//
// It is also where the scheduled sweeps live — the four booking cron jobs — so
// that a rule is written once whether a person or a timer triggers it.
type Service struct {
	// Facade carries the reads other domains enter this one through. It is
	// embedded rather than re-proxied so there is one implementation of each:
	// a rule added to a cross-domain read lands there and applies whether the
	// caller is another domain, a handler or a sweep.
	//
	// Service.Update shadows Facade.Update deliberately — the owner's editing
	// use case is this domain's own, and the bare write behind it stays
	// reachable as s.Facade.Update.
	*Facade

	store        Store
	series       SeriesStore
	clients      ClientStore
	complexes    ComplexReader
	courts       CourtReader
	payments     PaymentStore
	locks        SlotLocker
	checkout     Checkout
	refunds      Refunder
	linkResolver LinkResolver
	linkTokens   LinkTokenStore
	notify       Notifier
	realtime     Broadcaster
	audit        Recorder
	logger       *slog.Logger
	cfg          Config
	run          func(func())
	waitlist     SlotFreedNotifier
	freedSlots   FreedSlotListener
	reconciler   PaymentReconciler
	// holdExpiries records the bookings the release sweep expires and reads
	// back the ones to ask MercadoPago about; see SetHoldExpiries.
	holdExpiries HoldExpiryStore
	// now is the clock the fixed weekly series reason by; tests replace it.
	now func() time.Time
}

// SetHoldExpiries gives the release sweep the record of bookings cancelled by
// hold expiry (cron.go, reconcileExpiredHolds). cmd/api sets it to the same
// booking store as Dependencies.Store, before the first sweep runs. Without
// it the sweep expires bookings without recording them, as it did before
// that record existed, and never asks about them again.
func (s *Service) SetHoldExpiries(h HoldExpiryStore) {
	s.holdExpiries = h
}

// NewService returns a Service backed by the given dependencies.
func NewService(d Dependencies, cfg Config) *Service {
	return &Service{
		Facade:       d.Facade,
		store:        d.Store,
		series:       d.Series,
		clients:      d.Clients,
		complexes:    d.Complexes,
		courts:       d.Courts,
		payments:     d.Payments,
		locks:        d.Locks,
		checkout:     d.Checkout,
		refunds:      d.Refunds,
		linkResolver: d.LinkResolver,
		linkTokens:   d.LinkTokens,
		notify:       d.Notify,
		realtime:     d.Realtime,
		audit:        d.Audit,
		logger:       d.Logger,
		cfg:          cfg,
		run:          d.Run,
		waitlist:     d.Waitlist,
		freedSlots:   d.FreedSlots,
		reconciler:   d.Reconciler,
		now:          time.Now,
	}
}

// ---------------------------------------------------------------------------
// The owner's booking list and detail
// ---------------------------------------------------------------------------

// ListInput is a validated request for one complex's bookings on one day.
type ListInput struct {
	Date    time.Time
	Status  string
	Search  string
	Filters data.Filters
}

// List returns a complex's bookings for one day, narrowed by the dashboard's
// status and free-text filters. The filtering is done here rather than in SQL
// because a single day's volume is small.
func (s *Service) List(ctx context.Context, complexID uuid.UUID, in ListInput) ([]*bookingstore.Booking, data.Metadata, error) {
	bookings, metadata, err := s.store.GetByComplex(ctx, complexID, in.Date, in.Date, in.Filters)
	if err != nil {
		return nil, data.Metadata{}, err
	}

	if in.Status == "" && in.Search == "" {
		return bookings, metadata, nil
	}

	searchLower := strings.ToLower(in.Search)
	filtered := make([]*bookingstore.Booking, 0, len(bookings))
	for _, b := range bookings {
		if in.Status != "" && b.Status != bookingstore.BookingStatus(in.Status) {
			continue
		}
		if in.Search != "" &&
			!strings.Contains(strings.ToLower(b.ClientName), searchLower) &&
			!strings.Contains(b.ClientPhone, in.Search) {
			continue
		}
		filtered = append(filtered, b)
	}
	return filtered, metadata, nil
}

// Detail is one booking with everything the owner's detail view shows: the
// client it is for, the MercadoPago-preferred payment row, and the whole
// ledger behind it.
type Detail struct {
	Booking *bookingstore.Booking
	// Client is nil when the client row is gone.
	Client *clientstore.Client
	// Payment is nil when the booking carries no payment row yet.
	Payment  *paymentstore.Payment
	Payments []*paymentstore.Payment
}

// ownedBooking loads a booking and hides one that belongs to another complex:
// it answers the same ErrRecordNotFound a booking that does not exist answers,
// so a probe cannot tell the two apart.
func (s *Service) ownedBooking(ctx context.Context, complexID, bookingID uuid.UUID) (*bookingstore.Booking, error) {
	booking, err := s.store.GetByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if booking.ComplexID != complexID {
		return nil, data.ErrRecordNotFound
	}
	return booking, nil
}

// Get returns one booking of a complex with its client and its payments.
//
// The whole ledger is read, not just the single MercadoPago-preferred row: a
// booking can carry more than one payment (a deposit paid online plus a balance
// confirmed in cash), and the detail view has to show every one of them.
func (s *Service) Get(ctx context.Context, complexID, bookingID uuid.UUID) (Detail, error) {
	booking, err := s.ownedBooking(ctx, complexID, bookingID)
	if err != nil {
		return Detail{}, err
	}

	// A storefront booking still waiting for its payment has no client yet.
	var client *clientstore.Client
	if booking.HasClient() {
		client, err = s.clients.GetByID(ctx, booking.ClientID)
		if err != nil && !errors.Is(err, data.ErrRecordNotFound) {
			return Detail{}, err
		}
	}

	payment, err := s.payments.GetByBookingID(ctx, booking.ID)
	if err != nil && !errors.Is(err, data.ErrRecordNotFound) {
		return Detail{}, err
	}

	payments, err := s.payments.ListByBookingID(ctx, booking.ID)
	if err != nil {
		return Detail{}, err
	}
	if payments == nil {
		payments = []*paymentstore.Payment{}
	}

	return Detail{Booking: booking, Client: client, Payment: payment, Payments: payments}, nil
}

// UpdateInput is a request to edit a booking. Every field is optional; an
// omitted one keeps its current value.
type UpdateInput struct {
	Status           *string
	CollectionStatus *string
	RefundStatus     *string
	Notes            *string
}

// cancelPaidViaUpdateMessage refuses cancelling a paid booking through the
// generic edit: money was collected and nothing is being given back yet, which
// is the pair the refund endpoint exists to handle.
const cancelPaidViaUpdateMessage = "cannot cancel a paid booking via update, use the /cancel endpoint"

// Update applies an owner's edit to a booking, enforcing the three transition
// matrices — status, collection and refund — that decide which moves are legal
// from the state the booking is in.
//
// The order of the checks is the behaviour: a refusal that is decided on the
// spot (a paid booking being cancelled here, a money-axis transition) answers
// immediately, while a status refusal joins the field errors the request is
// answered with at the end. That is why the whole sequence lives in one method
// rather than being split between a shape check and a rule check.
//
// It is one cohesive state transition, and splitting it per axis would relocate
// sequential steps into helpers without reducing what a reader holds at once.
//
//nolint:funlen // see the cohesion note above
func (s *Service) Update(ctx context.Context, complexID uuid.UUID, actor Actor, bookingID uuid.UUID, in UpdateInput) (*bookingstore.Booking, error) {
	booking, err := s.ownedBooking(ctx, complexID, bookingID)
	if err != nil {
		return nil, err
	}
	previousStatus := booking.Status

	// The snapshot above was read outside any lock, and the write below
	// rebuilds every column from it. UpdateIfUnchanged applies it only while
	// the row is still the one read, so a cancellation or payment that
	// committed in between refuses the edit instead of being reverted. The
	// bookings_forbid_status_reversal trigger does not cover that case.
	v := validator.New()

	if in.Status != nil {
		// The requested value as the type the column speaks, once, so the
		// matrix and the labels below are indexed by the same thing the booking
		// carries rather than by a bare string that happens to spell it.
		wantStatus := bookingstore.BookingStatus(*in.Status)
		v.Check(wantStatus.Valid(), "status", "must be pending, confirmed, cancelled, completed, or no_show")

		// Validate state transitions.
		allowedTransitions := map[bookingstore.BookingStatus]map[bookingstore.BookingStatus]bool{
			bookingstore.BookingStatusPending: {
				bookingstore.BookingStatusConfirmed: true,
				bookingstore.BookingStatusCancelled: true,
			},
			bookingstore.BookingStatusConfirmed: {
				bookingstore.BookingStatusCancelled: true,
				bookingstore.BookingStatusCompleted: true,
				bookingstore.BookingStatusNoShow:    true,
			},
			bookingstore.BookingStatusCancelled: {},
			bookingstore.BookingStatusCompleted: {bookingstore.BookingStatusNoShow: true},
			bookingstore.BookingStatusNoShow:    {},
		}
		if allowed, ok := allowedTransitions[booking.Status]; ok {
			if !allowed[wantStatus] && wantStatus != booking.Status {
				fromLabel := bookingStatusLabels[booking.Status]
				toLabel := bookingStatusLabels[wantStatus]
				v.AddError("status", fmt.Sprintf("cannot change from '%s' to '%s'", fromLabel, toLabel))
			}
		}
		// Nobody can have failed to show up for hours that have not started,
		// the same rule MarkAttended applies to the other half of attendance.
		if wantStatus == bookingstore.BookingStatusNoShow && wantStatus != booking.Status &&
			booking.StartsAt.After(s.now()) {
			v.AddError("status", notStartedMessage)
		}

		// Prevent cancelling a paid booking via generic update — use the cancel or refund endpoint instead.
		//
		// Money was collected AND nothing is being given back yet, which is the
		// pair the single payment_status enum spelled 'deposit_paid' or
		// 'fully_paid'. Both halves are load-bearing: a booking already mid- or
		// post-refund was cancellable here before the payment_status split and still is,
		// because the refund pipeline has already decided what happens to that
		// money.
		if wantStatus == bookingstore.BookingStatusCancelled &&
			booking.CollectionStatus != bookingstore.CollectionStatusUnpaid &&
			booking.RefundStatus == bookingstore.RefundStatusNone {
			return nil, &StateError{Message: cancelPaidViaUpdateMessage}
		}

		booking.Status = wantStatus
		// Attendance belongs to a completed booking only
		// (bookings_attended_only_completed); the store's write drops it the
		// same way, and the booking answered here has to agree with the row.
		if wantStatus != bookingstore.BookingStatusCompleted {
			booking.AttendedAt = nil
		}
	}
	if in.CollectionStatus != nil {
		wantCollection := bookingstore.CollectionStatus(*in.CollectionStatus)
		v.Check(wantCollection.Valid(), "collection_status",
			"must be unpaid, deposit_paid or fully_paid")

		// Collection only moves upward. This is the half of the old
		// validPaymentTransitions matrix that lived on the money-in axis
		// (unpaid -> deposit_paid/fully_paid, deposit_paid -> fully_paid); the
		// refund half is the matrix below. The database refuses the return to
		// 'unpaid' as well, in bookings_forbid_status_reversal — this is the
		// policy above that floor, and it also refuses fully_paid ->
		// deposit_paid, which the floor deliberately does not (see the bookings
		// section of db/migrations/001_init.sql for why the floor stops short).
		validCollectionTransitions := map[bookingstore.CollectionStatus]map[bookingstore.CollectionStatus]bool{
			bookingstore.CollectionStatusUnpaid: {
				bookingstore.CollectionStatusDepositPaid: true,
				bookingstore.CollectionStatusFullyPaid:   true,
			},
			bookingstore.CollectionStatusDepositPaid: {bookingstore.CollectionStatusFullyPaid: true},
			bookingstore.CollectionStatusFullyPaid:   {},
		}
		collectionLabels := map[bookingstore.CollectionStatus]string{
			bookingstore.CollectionStatusUnpaid:      "sin pago",
			bookingstore.CollectionStatusDepositPaid: "seña pagada",
			bookingstore.CollectionStatusFullyPaid:   "pago completo",
		}
		if allowed, ok := validCollectionTransitions[booking.CollectionStatus]; ok {
			if !allowed[wantCollection] && wantCollection != booking.CollectionStatus {
				return nil, &ConflictError{Message: fmt.Sprintf(
					"cannot change payment status from '%s' to '%s'",
					collectionLabels[booking.CollectionStatus], collectionLabels[wantCollection])}
			}
		}

		booking.CollectionStatus = wantCollection
	}
	if in.RefundStatus != nil {
		// 'partial' is deliberately absent from the settable statuses: it names a
		// booking whose MercadoPago-backed rows were refunded automatically and
		// whose cash/transfer rows are still owed by hand, and only the refund
		// pipeline that computed that split may set it (internal/payments/refund.go).
		// A staff edit may not move a booking off 'partial' either. The move to
		// 'full' belongs to the manual-refund endpoint, which runs once the owner
		// confirms the cash portion came back by hand. A generic edit that sets
		// 'full' skips that confirmation, so any change away from 'partial' is
		// refused below with 422.
		wantRefund := bookingstore.RefundStatus(*in.RefundStatus)
		// Not RefundStatus.Valid(): that answers "could this be in the column",
		// which includes 'partial', and this answers the narrower "may a staff
		// edit ask for it", which does not. See the note above and Valid's own.
		settableRefundStatuses := map[bookingstore.RefundStatus]bool{
			bookingstore.RefundStatusNone:    true,
			bookingstore.RefundStatusPending: true,
			bookingstore.RefundStatusFull:    true,
		}
		v.Check(settableRefundStatuses[wantRefund], "refund_status",
			"must be none, pending or full")

		validRefundTransitions := map[bookingstore.RefundStatus]map[bookingstore.RefundStatus]bool{
			bookingstore.RefundStatusNone:    {bookingstore.RefundStatusPending: true},
			bookingstore.RefundStatusPending: {bookingstore.RefundStatusFull: true},
			bookingstore.RefundStatusFull:    {},
		}
		refundLabels := map[bookingstore.RefundStatus]string{
			bookingstore.RefundStatusNone:    "sin reembolso",
			bookingstore.RefundStatusPending: "reembolso pendiente",
			bookingstore.RefundStatusPartial: "reembolso parcial",
			bookingstore.RefundStatusFull:    "reembolsado",
		}
		// Checked before the matrix, so a partial booking can never fall through
		// it: any change away from 'partial' is a 422 on the field.
		if booking.RefundStatus == bookingstore.RefundStatusPartial {
			if wantRefund != booking.RefundStatus {
				v.AddError("refund_status", "a partial refund is closed only by the manual refund endpoint")
			}
		} else if allowed, ok := validRefundTransitions[booking.RefundStatus]; ok {
			if !allowed[wantRefund] && wantRefund != booking.RefundStatus {
				return nil, &ConflictError{Message: fmt.Sprintf(
					"cannot change payment status from '%s' to '%s'",
					refundLabels[booking.RefundStatus], refundLabels[wantRefund])}
			}
		}

		booking.RefundStatus = wantRefund
	}
	if in.Notes != nil {
		booking.Notes = in.Notes
	}

	if !v.Valid() {
		return nil, &ValidationError{Errors: v.Errors}
	}

	if err := s.store.UpdateIfUnchanged(ctx, booking); err != nil {
		// The row moved, or was removed, between the read above and this write.
		// Either way the snapshot is stale, and the owner is answered 409.
		if errors.Is(err, data.ErrEditConflict) {
			return nil, ErrEditConflict
		}
		return nil, err
	}

	s.record(actor, complexID, "update", &booking.ID, booking)

	// Increment no_shows counter when owner marks a booking as no_show, once:
	// resending the status of a booking already absent counts nothing.
	if in.Status != nil && booking.Status == bookingstore.BookingStatusNoShow &&
		previousStatus != bookingstore.BookingStatusNoShow && booking.HasClient() {
		if err := s.clients.IncrementNoShows(ctx, booking.ClientID); err != nil {
			s.logger.Error("update booking: failed to increment no_shows", "error", err, "client_id", booking.ClientID)
		}
	}

	// A status the edit just moved to tells the client, once: resending the
	// status a booking already holds changes nothing and says nothing.
	if in.Status != nil && booking.Status != previousStatus {
		switch booking.Status {
		case bookingstore.BookingStatusCancelled:
			s.finishEditCancel(ctx, complexID, booking, previousStatus)
		case bookingstore.BookingStatusNoShow:
			s.notifyNoShow(ctx, complexID, booking)
		}
	}

	s.realtime.PublishBookingChanged(complexID)

	return booking, nil
}

// bookingStatusLabels names each status the way the owner's refusals spell it.
var bookingStatusLabels = map[bookingstore.BookingStatus]string{
	bookingstore.BookingStatusPending:   "pendiente",
	bookingstore.BookingStatusConfirmed: "confirmada",
	bookingstore.BookingStatusCancelled: "cancelada",
	bookingstore.BookingStatusCompleted: "completada",
	bookingstore.BookingStatusNoShow:    "ausente",
}

// notStartedMessage refuses a no-show on a booking whose hours are still
// ahead: nobody has failed to come yet.
const notStartedMessage = "the booking has not started yet"

// notFinishedMessage refuses marking attendance on a booking whose hours are
// still ahead or under way: nobody can have shown up for all of it yet.
const notFinishedMessage = "the booking has not finished yet"

// markAttendedRaceMessage is what the owner is told when the booking moved
// between the read that allowed the mark and the write that would record it.
const markAttendedRaceMessage = "this booking's status changed before attendance could be marked, refresh and check it"

// MarkAttended records that the client of a finished booking came: the booking
// ends 'completed' with attended_at stamped. It accepts a confirmed booking
// whose hours are over (the completion sweep runs every 30 minutes and may not
// have reached it) and a completed one nobody marked. A booking already marked
// answers as it stands, so a retried request changes nothing. Any other status,
// or hours still ahead, is a 422 on status.
//
// The checks on the read are what the owner is answered with; the store's
// UPDATE decides them again on the row itself, so a cancellation or no-show
// that commits in between is never overwritten.
func (s *Service) MarkAttended(ctx context.Context, complexID uuid.UUID, actor Actor, bookingID uuid.UUID) (*bookingstore.Booking, error) {
	booking, err := s.ownedBooking(ctx, complexID, bookingID)
	if err != nil {
		return nil, err
	}

	switch {
	case booking.Status == bookingstore.BookingStatusCompleted && booking.AttendedAt != nil:
		return booking, nil
	case booking.Status != bookingstore.BookingStatusConfirmed && booking.Status != bookingstore.BookingStatusCompleted:
		return nil, &FieldError{Field: "status", Message: fmt.Sprintf(
			"cannot mark attendance on a booking that is '%s'", bookingStatusLabels[booking.Status])}
	case booking.Status == bookingstore.BookingStatusConfirmed && booking.EndsAt.After(s.now()):
		return nil, &FieldError{Field: "status", Message: notFinishedMessage}
	}

	marked, err := s.store.MarkAttended(ctx, complexID, bookingID)
	if err != nil {
		return nil, err
	}

	// Re-read either way: a write needs the row as it now stands (status and
	// attended_at as the database stamped them), and no write needs telling a
	// concurrent mark, which is this request's own outcome, from a booking
	// that moved somewhere attendance cannot follow.
	current, err := s.ownedBooking(ctx, complexID, bookingID)
	if err != nil {
		return nil, err
	}
	if !marked {
		if current.Status == bookingstore.BookingStatusCompleted && current.AttendedAt != nil {
			return current, nil
		}
		return nil, &ConflictError{Message: markAttendedRaceMessage}
	}

	s.record(actor, complexID, "attended", &current.ID, current)
	s.realtime.PublishBookingChanged(complexID)
	return current, nil
}

// unpricedSlotMessage is what both write paths tell a client who asked for a
// slot no price rule covers. It is a business answer, not a fault: the court is
// configured and the complex is open, and this particular position is simply
// not for sale.
const unpricedSlotMessage = "the selected time has no price configured and cannot be booked"

// findPrice answers what one slot costs, and refuses when nothing prices it.
//
// It used to answer that question with a fallback ladder of its own — the band
// covering the slot, then any band for that weekday, then whichever price row
// the query happened to return first — while the availability grid answered the
// same question with pricing.SlotPrice, which has no fallback at all. Two
// answers to one question, and they disagreed exactly where it costs money: a
// slot no band covers is omitted from the storefront and was sold here at the
// first band for that weekday, which under GetCourtPrices' `ORDER BY day_type,
// time_from` is the earliest — the base band. A court whose peak window stops
// short of closing time therefore charged off-peak for peak hours, and a court
// with no bands for that weekday at all charged another weekday's price
// outright. The number the client was shown was never the number they paid.
//
// The overlap half of that defect is already closed in the schema: the
// court_prices_no_overlapping_rule exclusion constraint makes at most one
// band cover any given minute, which is what makes a first-match loop correct
// rather than merely repeatable. What was left was the fallback, and the fix is
// to stop having a second implementation to fall back in.
//
// pricing.ErrNoPriceRule travels out unwrapped so both callers can answer 409
// rather than 500.
//
// It prices the whole booking span, not one slot: court_prices.price is now an
// hourly rate, and a booking's chosen duration can cross a band boundary the
// same way a run of consecutive slots used to.
func (s *Service) findPrice(ctx context.Context, complexID, courtID uuid.UUID, date time.Time, startTime string, durationMinutes int) (int, error) {
	prices, err := s.courts.GetPrices(ctx, courtID)
	if err != nil {
		return 0, err
	}

	// Which window sold this hour decides which rate card prices it. For a
	// venue trading past midnight that is not the calendar day: an hour at
	// 00:30 came out of the previous night's window while that window was
	// still open, and pays that night's rate. See priceWindow.
	schedules, err := s.complexes.GetSchedules(ctx, complexID)
	if err != nil {
		return 0, err
	}
	window := priceWindow(schedules, date, startTime)
	return pricing.BookingPrice(prices, window.Day, window.StartMin, durationMinutes)
}

// ---------------------------------------------------------------------------
// Creating a booking from the owner's dashboard
// ---------------------------------------------------------------------------

// CreateInput is a validated request to book from the dashboard.
type CreateInput struct {
	CourtID         uuid.UUID
	Date            time.Time
	StartTime       string
	DurationMinutes int
	ClientFirstName string
	ClientLastName  string
	ClientPhone     string
	ClientEmail     string
	Notes           string
	PaymentMethod   string
	PaymentOption   string
	DepositAmount   *int
	Price           *int

	// seriesID marks the booking as an occurrence of a fixed weekly series; the
	// store then records its date as generated in the same transaction.
	seriesID *uuid.UUID
	// client is the already-resolved client, so a series resolves its person
	// once rather than once per occurrence.
	client *clientstore.Client
}

// preparedBooking is a validated, priced booking ready to be written, with what
// the confirmation that follows a manual booking needs.
type preparedBooking struct {
	booking *bookingstore.Booking
	counter *bookingstore.CounterPayment
	court   *courtstore.Court
	client  *clientstore.Client
}

// Create books a court from the owner's dashboard. Unlike the public flow there
// is no payment step: the owner is trusted, so the booking is confirmed
// immediately.
//
// It is one cohesive write — check the court, price it, resolve the client,
// insert, tell everyone — and splitting it would spread a single
// transaction-like sequence across helpers.
//
//nolint:funlen // see the cohesion note above
func (s *Service) Create(ctx context.Context, complex *complexstore.Complex, actor Actor, in CreateInput) (*bookingstore.Booking, error) {
	p, err := s.prepareCreate(ctx, complex, actor, in)
	if err != nil {
		return nil, err
	}
	booking, court, client := p.booking, p.court, p.client
	if err := s.store.InsertSafeWithPayment(ctx, booking, p.counter); err != nil {
		return nil, err
	}

	s.record(actor, complex.ID, "create", &booking.ID, booking)

	// Send booking confirmation notification.
	clientEmail := ""
	if client.Email != nil {
		clientEmail = *client.Email
	}
	// InsertSafe already minted this booking's access token
	// (bookingstore.Booking.LinkToken); it is the credential every public route
	// authorizes on, not the booking's primary key.
	cancelURL := booklink.Cancel(s.cfg.PublicURL, complex.Slug, booking.LinkToken)
	mapsURL := booklink.MapsURL(complex.Name, complex.Address, complex.City, complex.Latitude, complex.Longitude)
	address := booklink.Address(complex.Address, complex.City)
	clientFullName := client.FirstName + " " + client.LastName
	// Read off the booking that was just written, so a staff booking entered
	// with nothing collected reports a $0 deposit rather than quoting one
	// nobody paid.
	confirmDepositAmount, confirmBalanceAmount := notifications.PaymentAmounts(booking.Price, booking.DepositAmount, booking.CollectionStatus.String())
	if err := s.notify.BookingConfirmed(notifications.BookingConfirmation{
		// SourceStaffCreate, and not a free-text label: this constant is what
		// suppresses the owner's "Nueva reserva" email, since the owner is the
		// person who just made this booking.
		Source:        notifications.SourceStaffCreate,
		Email:         clientEmail,
		ComplexName:   complex.Name,
		CourtName:     court.Name,
		ClientName:    clientFullName,
		Date:          booking.Date.Format("02/01"),
		StartTime:     timezone.HoursLabel(booking.StartsAt, booking.EndsAt),
		CancelURL:     cancelURL,
		Address:       address,
		MapsURL:       mapsURL,
		DepositAmount: confirmDepositAmount,
		BalanceAmount: confirmBalanceAmount,
		PaymentState:  notifications.PaymentState(booking.CollectionStatus.String()),
		CancellationLine: notifications.CancellationLine(complex.CancellationHours, s.cfg.GracePeriod,
			pricing.WithinStandardWindow(booking, complex.CancellationHours)),
		ComplexPhone: complex.Phone,
		OwnerID:      complex.OwnerID.String(),
		BookingID:    booking.ID.String(),
	}); err != nil {
		// The booking is written and the owner is looking at it, so a lost
		// confirmation must not fail the request. It is reported with the
		// booking so it can be resent.
		s.logger.Error("create booking: the client's confirmation email was not queued",
			"error", err, "booking_id", booking.ID, "complex_id", complex.ID)
	}

	s.realtime.PublishBookingChanged(complex.ID)

	return booking, nil
}

// prepareCreate is everything Create does before it writes: it checks the
// court, the hour, the blocked slots and the price, resolves the client and
// builds the booking. A fixed weekly series runs every occurrence through it
// too, so a generated booking is validated and priced exactly like one the
// owner typed in.
//
//nolint:funlen // see Create's cohesion note
func (s *Service) prepareCreate(ctx context.Context, complex *complexstore.Complex, actor Actor, in CreateInput) (*preparedBooking, error) {
	// Verify court belongs to complex.
	court, err := s.courts.GetByID(ctx, in.CourtID)
	if err != nil {
		return nil, err
	}
	if court.ComplexID != complex.ID {
		return nil, data.ErrRecordNotFound
	}

	// Staff may book any hour of the day, whether or not the complex is open
	// then, or on the grid the storefront renders — that check belongs to the
	// public path alone (PublicBook), which still validates against courtGrid.
	// One thing remains non-negotiable here: the start must fall on the
	// package's 30-minute grid step, or it takes a position no slot lock and no
	// other request can name.
	//
	// A midnight refusal used to sit beside it, because a booking was one row
	// with a single date, start time and stored end time, and the start had
	// to be the
	// smaller of the two. A booking now carries a range that crosses midnight
	// without noticing (the generated span), the check that forbade it is gone
	// (a booking may cross midnight), and a 23:00 booking on a court open until 02:00 is
	// an ordinary sale rather than a shape the database cannot hold. What stops
	// two of them landing on one court is the exclusion constraint, which does
	// not care which day either end falls on.
	if !slots.OnGridStep(in.StartTime) {
		return nil, &FieldError{Field: "start_time", Message: offBoundaryMessage}
	}

	// Hours the owner has taken off sale are off sale to the owner's own
	// dashboard too. The blocked-slot write already refuses to block over a
	// live booking; this is the other direction, which nothing enforced.
	// The end comes from adding the duration to the start instant, never from
	// parsing the end string: slots.Add wraps at midnight, so a 23:00 booking of
	// sixty minutes would read as ending before it began.
	// The candidate's instants are built on the product's wall-clock, the same
	// one blockedDays anchors the block side to. date is parsed as midnight UTC
	// here, and slots.At carries a date's location through, so leaving it
	// unanchored put both sides three hours out — which happened to cancel out
	// on this path and did not on the confirmation path (see grid.go).
	startAt := slots.At(timezone.Day(in.Date), in.StartTime)
	endAt := startAt.Add(time.Duration(in.DurationMinutes) * time.Minute)

	blocked, err := s.slotIsBlocked(ctx, court.ID, in.Date, startAt, endAt)
	if err != nil {
		return nil, err
	}
	if blocked {
		return nil, &ConflictError{Message: blockedSlotMessage}
	}
	// Hours a fixed weekly series holds are as unavailable to the owner's
	// dashboard as a booking's. The series' own occurrence is the one exception
	// (in.seriesID), which is how the job books its date.
	held, err := s.heldByFixedBooking(ctx, court.ID, in.Date, startAt, endAt, in.seriesID)
	if err != nil {
		return nil, err
	}
	if held {
		return nil, &ConflictError{Message: fixedBookingMessage}
	}
	// So are the hours an open-play event or a tournament match holds: the owner
	// cancels the event, or unschedules the match, to free its court.
	holding, err := s.occupancyHolding(ctx, court.ID, in.Date, startAt, endAt)
	if err != nil {
		return nil, err
	}
	switch holding {
	case "":
	case bookingstore.OccupancyMatch:
		return nil, &ConflictError{Message: matchBookingMessage}
	default:
		return nil, &ConflictError{Message: eventBookingMessage}
	}

	// An explicit price overrides the computed one outright — the owner's
	// dashboard may book hours no price rule covers, and this is the only way
	// such a booking can be priced at all. When price is absent, computing it
	// is unchanged from before.
	var totalPrice int
	if in.Price != nil {
		totalPrice = *in.Price
	} else {
		computedPrice, priceErr := s.findPrice(ctx, court.ComplexID, court.ID, in.Date, in.StartTime, in.DurationMinutes)
		if priceErr != nil {
			// A booking no rule fully covers is not for sale on its own — but
			// unlike the public path, the owner can still make it one by
			// supplying price explicitly. The field-level error is what lets
			// the dashboard show the manual price input instead of a dead end.
			if errors.Is(priceErr, pricing.ErrNoPriceRule) {
				return nil, &FieldError{Field: "price", Message: httpx.CodePriceRequired}
			}
			return nil, priceErr
		}
		totalPrice = computedPrice
	}

	if complex.DepositPercentage > 100 {
		return nil, &FieldError{Field: "deposit_percentage", Message: httpx.CodeDepositOver100}
	}

	depositAmount := totalPrice * complex.DepositPercentage / 100

	// Determine collection status based on payment_option. A booking created
	// here has nothing to give back yet, so the refund axis stays at its column
	// default of 'none' and is not named.
	collectionStatus := bookingstore.CollectionStatus(bookingstore.CollectionStatusUnpaid)
	switch in.PaymentOption {
	case "deposit":
		// The deposit is money the owner says was taken at the counter, so its
		// amount is theirs to state: the complex's percentage is what the
		// storefront asks for online, not what changed hands here.
		if in.DepositAmount == nil || *in.DepositAmount <= 0 {
			return nil, &FieldError{Field: "deposit_amount", Message: "must be provided"}
		}
		if *in.DepositAmount > totalPrice {
			return nil, &FieldError{Field: "deposit_amount", Message: httpx.CodeDepositExceedsPrice}
		}
		depositAmount = *in.DepositAmount
		collectionStatus = bookingstore.CollectionStatusDepositPaid
		if depositAmount == totalPrice {
			// A deposit of the whole price is the whole price.
			collectionStatus = bookingstore.CollectionStatusFullyPaid
		}
	case "full":
		collectionStatus = bookingstore.CollectionStatusFullyPaid
	}

	// Get or create client. This is the authenticated owner path
	// (requireComplexOwner), so a name correction on an existing phone match
	// is trusted the way the public path's is not — see
	// clientstore.Store.GetOrCreate's comment on allowNameUpdate.
	client := in.client
	if client == nil {
		client, err = s.clients.GetOrCreate(ctx, complex.ID, in.ClientFirstName, in.ClientLastName, in.ClientPhone, in.ClientEmail, true)
		if err != nil {
			return nil, err
		}
	}

	if client.IsBlocked {
		return nil, &ConflictError{Message: "client is blocked, cannot create booking"}
	}

	if actor.UserID == nil {
		return nil, ErrNoActor
	}
	var notes *string
	if in.Notes != "" {
		notes = &in.Notes
	}

	booking := &bookingstore.Booking{
		ComplexID:        complex.ID,
		CourtID:          in.CourtID,
		ClientID:         client.ID,
		Date:             in.Date,
		StartTime:        in.StartTime,
		DurationMinutes:  in.DurationMinutes,
		Price:            totalPrice,
		DepositAmount:    depositAmount,
		Status:           "confirmed",
		CollectionStatus: collectionStatus,
		RefundStatus:     bookingstore.RefundStatusNone,
		Notes:            notes,
		CreatedBy:        actor.UserID,
		SeriesID:         in.seriesID,
	}

	// The counter payment taken at creation is written in the same transaction
	// as the booking. If it cannot be recorded, neither is the booking: the owner
	// gets an error instead of a 201 for money the books do not hold. Retrying is
	// safe because nothing was written.
	var counter *bookingstore.CounterPayment
	if in.PaymentMethod != "" && collectionStatus != bookingstore.CollectionStatusUnpaid {
		paymentAmount := totalPrice
		if collectionStatus == bookingstore.CollectionStatusDepositPaid {
			paymentAmount = depositAmount
		}
		counter = &bookingstore.CounterPayment{
			Amount: paymentAmount,
			Method: in.PaymentMethod,
			// payments.status still carries the shared payment_status enum
			// (the payment_status split took only bookings off it), and these two values
			// are legal in it.
			Status: collectionStatus.String(),
		}
	}
	return &preparedBooking{booking: booking, counter: counter, court: court, client: client}, nil
}

// ---------------------------------------------------------------------------
// Cancelling, confirming payment, closing out a manual refund
// ---------------------------------------------------------------------------

// CancelResult is what a staff cancellation produced: the booking as it now
// stands, and what became of the client's money.
type CancelResult struct {
	Booking *bookingstore.Booking
	Outcome paymentstore.RefundOutcome
	// AlreadyCancelled reports that the booking was cancelled before this
	// request arrived, so nothing was done and no refund was attempted.
	AlreadyCancelled bool
}

// Cancel cancels a booking from the owner's dashboard and returns whatever the
// client had paid.
//
// Cancelling an already-cancelled booking does nothing, so a retried request
// cannot refund twice. Completed and no-show bookings are terminal and refused.
//
// Staff cancellations refund regardless of the complex's cancellation window;
// only the public path applies it. That asymmetry is the product's, not an
// oversight — the owner cancelling is the venue's own decision, and it should
// not charge the client a penalty for it.
//
// It is one cohesive state transition — cancel, refund, notify, release — and
// splitting it would relocate sequential steps into helpers without reducing
// what a reader holds at once.
//
//nolint:funlen // see the cohesion note above
func (s *Service) Cancel(ctx context.Context, complex *complexstore.Complex, actor Actor, bookingID uuid.UUID, reason string) (CancelResult, error) {
	booking, err := s.ownedBooking(ctx, complex.ID, bookingID)
	if err != nil {
		return CancelResult{}, err
	}

	// Only pending/confirmed bookings can be cancelled. Terminal states are immutable.
	if booking.Status == "cancelled" || booking.Status == "completed" || booking.Status == "no_show" {
		if booking.Status == "cancelled" {
			// A retried cancellation answers from the row: the booking already
			// carries the payment status the refund path wrote, so nothing here
			// has to guess at an outcome this request did not produce.
			return CancelResult{Booking: booking, AlreadyCancelled: true}, nil
		}
		return CancelResult{}, &StateError{Message: fmt.Sprintf("cannot cancel a booking with status '%s'", booking.Status)}
	}

	previousStatus := booking.Status
	booking.Status = "cancelled"
	if reason != "" {
		notes := reason
		if booking.Notes != nil {
			notes = *booking.Notes + " | Cancelación: " + reason
		}
		booking.Notes = &notes
	}

	// owesRefund feeds both the marker write below and the refund dispatch
	// after Update — one expression, not two, so an edit that marks a
	// cancellation the money must not follow is, by construction, the same
	// edit that stops refunding it (refund-intent-durability spec's
	// load-bearing property). The staff path ignores the complex's refund
	// window entirely (see the comment above), so this reads only the
	// collection axis: money was taken, so money is owed back.
	owesRefund := booking.CollectionStatus != bookingstore.CollectionStatusUnpaid
	if owesRefund {
		now := time.Now()
		booking.RefundIntentAt = &now
	}

	if err := s.store.Update(ctx, booking); err != nil {
		return CancelResult{}, err
	}

	s.record(actor, complex.ID, "cancel", &booking.ID, booking)

	// Handle MP payment: expire the preference if unpaid, auto-refund if paid.
	var outcome paymentstore.RefundOutcome
	if !owesRefund {
		s.expireCheckoutPreference(ctx, booking, complex)
		outcome = paymentstore.RefundOutcome{Result: paymentstore.RefundNone, Reason: "the booking was never paid"}
	} else {
		outcome = s.refunds.AutoRefundStaffCancel(ctx, booking)
	}
	if outcome.NeedsAHuman() {
		// The owner is the person who has to hand the money back, and this
		// response is the only moment they are looking.
		//
		// Every manual outcome was already alerted where payments decided it
		// (MANUAL REFUND OWED, REFUND EXHAUSTED), so this line is marked as
		// reported: the same refund is not a second event.
		s.logger.ErrorContext(sentryx.MarkReported(ctx), "cancel booking: a refund is owed that must be returned by hand",
			"booking_id", booking.ID, "complex_id", complex.ID,
			"amount", outcome.AmountCentavos, "reason", outcome.Reason)
	}

	s.notifyCancelledAndRelease(ctx, booking, complex, outcome, notifications.SourceOwnerCancel, previousStatus)

	s.realtime.PublishBookingChanged(complex.ID)

	booking.RefundStatus = refundStatusAfter(booking, outcome)
	// ClaimRefund clears the marker in the database but cannot reach this
	// in-memory *Booking, so it is cleared here unconditionally: the field was
	// either never set, cleared inside a committed ClaimRefund, or cleared by
	// AutoRefundIfPaid's other exits — nil is correct in every case.
	booking.RefundIntentAt = nil

	return CancelResult{Booking: booking, Outcome: outcome}, nil
}

// ConfirmPaymentInput is a validated record of money the owner took at the
// counter, by any method but MercadoPago.
type ConfirmPaymentInput struct {
	Method string
	Amount int
}

// overBalanceMessage is the one wording an over-collection is answered with, whether
// the snapshot check in ConfirmPayment or the store's locked check refuses it.
func overBalanceMessage(balance int) string {
	return fmt.Sprintf("must not exceed the outstanding balance of %d", balance)
}

// ConfirmPayment records a payment the owner took at the counter, and confirms
// the booking it pays for.
//
// It is one cohesive state transition — check, price, commit — and splitting it
// would relocate sequential steps into helpers without reducing what a reader
// holds at once.
//
//nolint:funlen // see the cohesion note above
func (s *Service) ConfirmPayment(ctx context.Context, complexID uuid.UUID, actor Actor, bookingID uuid.UUID, in ConfirmPaymentInput) (*bookingstore.Booking, *paymentstore.Payment, error) {
	booking, err := s.ownedBooking(ctx, complexID, bookingID)
	if err != nil {
		return nil, nil, err
	}

	// Prevent confirming payment on cancelled or already-paid bookings.
	if booking.Status == "cancelled" {
		return nil, nil, &StateError{Message: "cannot confirm payment for a cancelled booking"}
	}
	if booking.CollectionStatus == bookingstore.CollectionStatusFullyPaid {
		return nil, nil, &StateError{Message: "esta reserva ya tiene pago confirmado"}
	}

	// A no-show is settled by the deposit it forfeited, not by collecting its
	// balance at the counter. The sales checkout refuses the same booking for
	// the same reason (salestore.ErrBookingNotPayable).
	if booking.Status == "no_show" {
		return nil, nil, &ConflictError{Message: "cannot confirm payment for a no-show booking"}
	}

	// The counter takes at most what the booking still owes. Anything above the
	// balance would overstate what the venue collected for this booking.
	v := validator.New()
	balance := booking.BalanceDue()
	v.Check(in.Amount <= balance, "amount", overBalanceMessage(balance))
	if !v.Valid() {
		return nil, nil, &ValidationError{Errors: v.Errors}
	}

	// Confirming a pending booking is what makes it hold its slot: until this
	// point the row does not stop anyone else, and afterwards it does. So it is
	// the second place that has to ask whether those hours are still on sale.
	//
	// InsertAndConfirmBooking re-checks the bookings table under the court-day
	// advisory lock, which is why a genuine race reaches here as
	// ErrSlotUnavailable. It does not look at blocked_slots at all, and neither
	// did this path — so an owner who blocked a court for maintenance after
	// a client started checkout could still be handed a confirmed booking on
	// it, taking the hours out of circulation for the maintenance and selling
	// them at the same time.
	blocked, err := s.slotIsBlocked(ctx, booking.CourtID, booking.Date, booking.StartsAt, booking.EndsAt)
	if err != nil {
		return nil, nil, err
	}
	if blocked {
		return nil, nil, &ConflictError{Message: blockedSlotMessage}
	}

	payment := &paymentstore.Payment{
		BookingID: booking.ID,
		ComplexID: booking.ComplexID,
		Amount:    in.Amount,
		Method:    in.Method,
		Status:    "fully_paid",
	}

	// Confirming payment also confirms the booking (prevents cron from
	// expiring a paid booking that was still in "pending" status).
	booking.RecordCounterPayment(in.Amount)
	if err := s.payments.InsertAndConfirmBooking(ctx, payment, booking); err != nil {
		// The store measures the amount again under the booking's row lock, because the
		// check above reads an unlocked snapshot that a concurrent collection can get
		// ahead of. Its refusal names the balance the locked row still owed, so the owner
		// gets the same 422 as the check above, with the figure that is true now.
		var over *paymentstore.AmountExceedsBalanceError
		if errors.As(err, &over) {
			return nil, nil, &ValidationError{Errors: map[string]string{"amount": overBalanceMessage(over.Balance)}}
		}
		return nil, nil, err
	}

	s.record(actor, complexID, "confirm_payment", &booking.ID, booking)
	s.realtime.PublishBookingChanged(complexID)
	s.notifyCounterPayment(ctx, complexID, booking, payment)

	return booking, payment, nil
}

// ManualRefundResult is what closing out a partial refund produced.
type ManualRefundResult struct {
	Booking  *bookingstore.Booking
	Payments []*paymentstore.Payment
	// Returned is the cash/transfer balance the owner has just confirmed they
	// handed back.
	Returned int
}

// ManualRefund closes out a partially refunded booking once the owner confirms
// they returned the cash/transfer balance to the client by hand.
//
// A booking reaches refund_status 'partial' when the refund pipeline
// auto-refunds its MercadoPago-backed payment rows but a sibling cash or
// transfer row is still owed — nothing automatic can return that money, and it
// stays owed until this records that a person did. It is the only path allowed
// to move a booking off 'partial' (see validRefundStatuses in Update); a
// generic edit may not.
func (s *Service) ManualRefund(ctx context.Context, complexID uuid.UUID, actor Actor, bookingID uuid.UUID) (ManualRefundResult, error) {
	booking, err := s.ownedBooking(ctx, complexID, bookingID)
	if err != nil {
		return ManualRefundResult{}, err
	}

	if booking.Status != "cancelled" || booking.RefundStatus != bookingstore.RefundStatusPartial {
		return ManualRefundResult{}, &StateError{Message: noManualRefundOwedMessage}
	}

	returned, err := s.payments.RecordManualRefund(ctx, booking.ID)
	if err != nil {
		if errors.Is(err, paymentstore.ErrNoManualRefundOwed) {
			// Locked under its own transaction, the booking no longer read
			// refund_status 'partial' — another request closed it out between
			// the read above and the write.
			return ManualRefundResult{}, &StateError{Message: noManualRefundOwedMessage}
		}
		if errors.Is(err, paymentstore.ErrMercadoPagoRefundPending) {
			// A conflict with the booking's current refund, not a request the
			// owner got wrong: it is answered 409 like a double-booking, and it
			// clears itself once the MercadoPago refund settles.
			return ManualRefundResult{}, &ConflictError{Message: mercadoPagoRefundPendingMessage}
		}
		return ManualRefundResult{}, err
	}

	booking.RefundStatus = bookingstore.RefundStatusFull

	// The close-out is committed: everything it owes the world happens before
	// the read below, whose failure would otherwise leave it untold for good (a
	// retry is refused as no longer owed).
	s.record(actor, complexID, "manual_refund", &booking.ID, booking)
	s.realtime.PublishBookingChanged(complexID)
	s.notifyManualRefund(ctx, complexID, booking, returned)

	payments, err := s.payments.ListByBookingID(ctx, booking.ID)
	if err != nil {
		return ManualRefundResult{}, err
	}

	return ManualRefundResult{Booking: booking, Payments: payments, Returned: returned}, nil
}

// noManualRefundOwedMessage is the one sentence both refusals answer with: the
// pre-check against the booking as it was read, and the store's own re-check
// under the lock.
const noManualRefundOwedMessage = "esta reserva no tiene una devolución manual pendiente"

// mercadoPagoRefundPendingMessage is the sentence the owner reads while a MercadoPago
// refund on the booking has not settled. It names the one thing blocking the close-out
// and what clears it.
const mercadoPagoRefundPendingMessage = "esta reserva tiene una devolución de MercadoPago pendiente; hasta que se resuelva no se puede cerrar la devolución manual"
