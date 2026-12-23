package bookings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/getsentry/sentry-go"
	"github.com/stodulski/vibe-server/internal/audit"
	authstore "github.com/stodulski/vibe-server/internal/auth/store"
	bookingstore "github.com/stodulski/vibe-server/internal/bookings/store"
	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/mp"
	"github.com/stodulski/vibe-server/internal/notifications"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
	"github.com/stodulski/vibe-server/internal/platform/sentryx"
	"github.com/stodulski/vibe-server/internal/slots"
	"github.com/stodulski/vibe-server/internal/timezone"
	"github.com/stodulski/vibe-server/internal/waitlist"
)

type stubStore struct {
	booking   *bookingstore.Booking
	list      []*bookingstore.Booking
	getErr    error
	listErr   error
	insertErr error
	// counterPaymentErr fails InsertSafeWithPayment the way a payment insert
	// that rolls the whole transaction back does: no booking may be recorded.
	counterPaymentErr error
	// payments receives the counter payment InsertSafeWithPayment writes, the
	// way the real transaction lands it in the payments table. newFixture links it.
	payments *stubPayments

	// onUpdate runs inside Update, so a test can put an event — a client
	// disconnecting, in particular — between two steps of a handler.
	onUpdate func()
	// updateErrFor decides Update's answer per booking, which is how a batch
	// sweep can be shown surviving one row the database refuses.
	updateErrFor func(*bookingstore.Booking) error

	// markAttendedErr is what MarkAttended answers instead of writing.
	markAttendedErr error
	// markAttendedRace runs inside MarkAttended before its predicate, standing in
	// for a writer that commits between the service's read and the store's write.
	markAttendedRace func(b *bookingstore.Booking)

	inserted []*bookingstore.Booking
	updated  []*bookingstore.Booking

	// booked is what GetBookedSlotsByCourtIDs answers: the spans other
	// bookings already hold, whatever day is asked about.
	booked []bookingstore.BookedSpan
	// eventsFn is what EventOccupancies answers; nil means no event holds anything.
	eventsFn func(complexID *uuid.UUID, courtIDs []uuid.UUID, from, to time.Time) []bookingstore.EventOccupancy
	// occurrencesFn is what SeriesOccurrences answers; the series fixture wires
	// it to the stub series store, which expands the rule the way the SQL
	// function does.
	occurrencesFn func(complexID *uuid.UUID, courtIDs []uuid.UUID, from, to time.Time) []bookingstore.SeriesOccurrence
	// beforeInsert runs first in InsertSafe, so a test can make the write
	// refuse the way the database does (an overlap, a date already generated).
	beforeInsert func(*bookingstore.Booking) error
	// abandonedUpdates counts writes that were handed a context already done,
	// so they never reached the database. See Update.
	abandonedUpdates int

	// The scheduled sweeps' inputs and what they were called with.
	dueForReminder []*bookingstore.CronBooking
	reminderErr    error
	reminderClocks []time.Time
	markSentErr    error
	markedSent     []uuid.UUID
	expiredPending []*bookingstore.CronBooking
	// The hold-expiry record: holdExpired is every booking ExpireHold wrote,
	// expiredToReconcile what ExpiredHoldsToReconcile reads from, and
	// holdReconciled/holdFailures what the sweep wrote back about them.
	holdExpired []uuid.UUID
	// checkoutReleased is every booking CancelReleasedCheckout wrote: a
	// visitor's release, recorded for one more MercadoPago ask but never as
	// an expiry.
	checkoutReleased []uuid.UUID
	// holdExtended is every booking ExtendHold kept live.
	holdExtended []uuid.UUID
	// holdExtendedFor is how long each ExtendHold asked the hold kept for.
	holdExtendedFor map[uuid.UUID]time.Duration
	// lapsingSoon is what PaymentsLapsingSoon answers.
	lapsingSoon        []*bookingstore.CronBooking
	expiredToReconcile []*bookingstore.CronBooking
	holdReconciled     []uuid.UUID
	holdFailures       map[uuid.UUID]int
	// unpaidHolds is what GetUnpaidPublicPendingEnriched answers, and
	// unpaidHoldsAsked the complex each call asked about.
	unpaidHolds      []*bookingstore.CronBooking
	unpaidHoldsAsked []uuid.UUID
	expiredErr       error
	expiryWindows    []time.Duration
	// completed is the complex of each booking the sweep reports completing, one
	// entry per booking, as the store returns them.
	completed     []uuid.UUID
	completeErr   error
	completeCalls int

	// Slot holds. holdErr fails InsertHold; holds, holdHashes, holdIPs and
	// holdCaps record what each InsertHold was handed. held is the hold
	// GetHold finds for heldHash; convertErr fails ConvertHold and converted
	// records the conversions. releaseFinds says whether ReleaseHold finds a
	// hold to delete. holdCalls records "insert"/"release" in call order.
	holdErr       error
	holds         []*bookingstore.Booking
	holdHashes    [][]byte
	holdIPs       []string
	holdCaps      []int
	held          *bookingstore.Booking
	heldHash      []byte
	convertErr    error
	converted     []*bookingstore.Booking
	releaseFinds  bool
	releasedHolds [][]byte
	holdCalls     []string
	expiredHolds  []bookingstore.ReleasedHold
	// leftHolds records the hashes RequestHoldRelease was handed. reclaimed
	// is the created_at ReclaimHold answers for heldHash (ErrHoldNotFound for
	// any other hash, or when reclaimGone), and reclaims records the hashes
	// asked. leftReleased is what ReleaseLeftHolds answers and leftGraces the
	// grace each call was handed.
	leftHolds           [][]byte
	reclaimed           time.Time
	reclaimGone         bool
	reclaims            [][]byte
	leftReleased        []bookingstore.ReleasedHold
	leftGraces          []time.Duration
	expiredHoldWindows  []time.Duration
	complexHoldsDeleted []uuid.UUID

	// publicIPs and publicCaps record the address and cap of every pre-hold
	// POST /book insert (InsertHold with no token); publicCapErr refuses it.
	publicIPs    []string
	publicCaps   []int
	publicCapErr error

	// liveHolds is what LiveHolds answers; liveHoldDays the days it was asked.
	liveHolds    []bookingstore.LiveHold
	liveHoldDays []time.Time
}

// InsertHold with a nil tokenHash is the pre-hold POST /book insert: the real
// store runs InsertSafe's insert with the address and the cap, so the stub
// records those and then is InsertSafe, which the pre-hold tests read.
func (s *stubStore) InsertHold(ctx context.Context, b *bookingstore.Booking, tokenHash []byte, ip string, maxPerIP int) error {
	if tokenHash == nil {
		s.publicIPs = append(s.publicIPs, ip)
		s.publicCaps = append(s.publicCaps, maxPerIP)
		if s.publicCapErr != nil {
			return s.publicCapErr
		}
		return s.InsertSafe(ctx, b)
	}
	s.holdCalls = append(s.holdCalls, "insert")
	if s.holdErr != nil {
		return s.holdErr
	}
	b.ID = uuid.New()
	b.CreatedAt = time.Now()
	b.StartsAt = slots.At(timezone.Day(b.Date), b.StartTime)
	b.EndsAt = b.StartsAt.Add(time.Duration(b.DurationMinutes) * time.Minute)
	s.holds = append(s.holds, b)
	s.holdHashes = append(s.holdHashes, tokenHash)
	s.holdIPs = append(s.holdIPs, ip)
	s.holdCaps = append(s.holdCaps, maxPerIP)
	return nil
}

func (s *stubStore) GetHold(_ context.Context, tokenHash []byte) (*bookingstore.Booking, error) {
	if s.held == nil || !bytes.Equal(tokenHash, s.heldHash) {
		return nil, data.ErrRecordNotFound
	}
	held := *s.held
	return &held, nil
}

func (s *stubStore) ConvertHold(_ context.Context, b *bookingstore.Booking, tokenHash []byte) error {
	if s.convertErr != nil {
		return s.convertErr
	}
	if !bytes.Equal(tokenHash, s.heldHash) {
		return bookingstore.ErrHoldNotFound
	}
	// The real ConvertHold leaves at least MinPaymentWindow to pay by moving
	// created_at, against the fixture's 15-minute window.
	if floor := time.Now().Add(bookingstore.MinPaymentWindow - 15*time.Minute); b.CreatedAt.Before(floor) {
		b.CreatedAt = floor
	}
	b.LinkToken = "stub-converted-link-token"
	s.converted = append(s.converted, b)
	return nil
}

func (s *stubStore) ReleaseHold(_ context.Context, tokenHash []byte) (bookingstore.ReleasedHold, bool, error) {
	s.holdCalls = append(s.holdCalls, "release")
	s.releasedHolds = append(s.releasedHolds, tokenHash)
	if !s.releaseFinds {
		return bookingstore.ReleasedHold{}, false, nil
	}
	return bookingstore.ReleasedHold{ComplexID: uuid.New(), Day: time.Now()}, true, nil
}

func (s *stubStore) RequestHoldRelease(_ context.Context, tokenHash []byte) error {
	s.holdCalls = append(s.holdCalls, "leave")
	s.leftHolds = append(s.leftHolds, tokenHash)
	return nil
}

func (s *stubStore) ReclaimHold(_ context.Context, tokenHash []byte) (time.Time, error) {
	s.reclaims = append(s.reclaims, tokenHash)
	if s.reclaimGone || !bytes.Equal(tokenHash, s.heldHash) {
		return time.Time{}, bookingstore.ErrHoldNotFound
	}
	return s.reclaimed, nil
}

func (s *stubStore) ReleaseLeftHolds(_ context.Context, grace time.Duration) ([]bookingstore.ReleasedHold, error) {
	s.leftGraces = append(s.leftGraces, grace)
	return s.leftReleased, nil
}

func (s *stubStore) DeleteExpiredHolds(_ context.Context, expiry time.Duration) ([]bookingstore.ReleasedHold, error) {
	s.expiredHoldWindows = append(s.expiredHoldWindows, expiry)
	return s.expiredHolds, nil
}

// LiveHolds answers liveHolds, whatever complex and day are asked about, and
// records the days asked.
func (s *stubStore) LiveHolds(_ context.Context, _ uuid.UUID, day time.Time) ([]bookingstore.LiveHold, error) {
	s.liveHoldDays = append(s.liveHoldDays, day)
	return s.liveHolds, nil
}

func (s *stubStore) DeleteComplexHolds(_ context.Context, complexID uuid.UUID) error {
	s.complexHoldsDeleted = append(s.complexHoldsDeleted, complexID)
	return nil
}

func (s *stubStore) GetByComplex(context.Context, uuid.UUID, time.Time, time.Time, data.Filters) ([]*bookingstore.Booking, data.Metadata, error) {
	return s.list, data.Metadata{}, s.listErr
}

func (s *stubStore) GetByID(context.Context, uuid.UUID) (*bookingstore.Booking, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.booking == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.booking, nil
}

func (s *stubStore) InsertSafe(_ context.Context, b *bookingstore.Booking) error {
	if s.insertErr != nil {
		return s.insertErr
	}
	if s.beforeInsert != nil {
		if err := s.beforeInsert(b); err != nil {
			return err
		}
	}
	b.ID = uuid.New()
	// The real InsertSafe returns lower(span) and upper(span) and writes them
	// onto the booking (internal/bookings/store/bookings.go), so every caller downstream
	// of an insert holds the two instants. The confirmation copy is rendered
	// from them, so a stub that left them zero would make a handler look like
	// it had nothing to say about the hours it just sold.
	b.StartsAt = slots.At(timezone.Day(b.Date), b.StartTime)
	b.EndsAt = b.StartsAt.Add(time.Duration(b.DurationMinutes) * time.Minute)
	// The real InsertSafe mints a booking link token inside the same
	// transaction (internal/bookings/store/bookings.go) and sets it here; mirror that so
	// a test asserting on booking.LinkToken sees the same shape production
	// does.
	b.LinkToken = "stub-link-token-" + b.ID.String()
	s.inserted = append(s.inserted, b)
	return nil
}

// InsertSafeWithPayment writes the booking and its counter payment as one unit,
// as the real store does inside one transaction: when the payment fails, the
// booking is not recorded either.
func (s *stubStore) InsertSafeWithPayment(ctx context.Context, b *bookingstore.Booking, p *bookingstore.CounterPayment) error {
	if s.counterPaymentErr != nil {
		return s.counterPaymentErr
	}
	if err := s.InsertSafe(ctx, b); err != nil {
		return err
	}
	if p != nil && s.payments != nil {
		s.payments.inserted = append(s.payments.inserted, &paymentstore.Payment{
			BookingID: b.ID, ComplexID: b.ComplexID,
			Amount: p.Amount, Method: p.Method, Status: p.Status,
		})
	}
	return nil
}

// UpdateIfUnchanged writes through Update. The stub's row is the caller's own
// pointer, so nothing can move it between the read and the write; a test that
// needs a racing writer uses its own store (see racingStore).
func (s *stubStore) UpdateIfUnchanged(ctx context.Context, b *bookingstore.Booking) error {
	return s.Update(ctx, b)
}

// MarkAttended applies the real store's predicate to the stub's own row: a
// confirmed booking whose span ended, or a completed one nobody marked yet.
// markAttendedErr fails it the way a database error would.
func (s *stubStore) MarkAttended(_ context.Context, complexID, bookingID uuid.UUID) (bool, error) {
	if s.markAttendedErr != nil {
		return false, s.markAttendedErr
	}
	b := s.booking
	if b == nil || b.ID != bookingID || b.ComplexID != complexID {
		return false, nil
	}
	if s.markAttendedRace != nil {
		s.markAttendedRace(b)
	}
	now := time.Now()
	ended := !b.EndsAt.After(now)
	if (b.Status == bookingstore.BookingStatusConfirmed && ended) ||
		(b.Status == bookingstore.BookingStatusCompleted && b.AttendedAt == nil) {
		b.Status = bookingstore.BookingStatusCompleted
		b.AttendedAt = &now
		s.updated = append(s.updated, b)
		return true, nil
	}
	return false, nil
}

// MarkManualBalanceOwed applies the same single-column write the real store
// does to the stub's own row: refund_status moves only from 'none'.
func (s *stubStore) MarkManualBalanceOwed(_ context.Context, b *bookingstore.Booking) error {
	if b.RefundStatus == bookingstore.RefundStatusNone {
		b.RefundStatus = bookingstore.RefundStatusPartial
	}
	return nil
}

func (s *stubStore) Update(ctx context.Context, b *bookingstore.Booking) error {
	// bookingstore hands ctx to pgx, which fails a statement on a context that is
	// already done when the statement is issued, so the write never lands. The
	// check happens on entry, before onUpdate: a disconnect that fires inside the
	// write is not a write that was refused. The stub has to refuse the same way,
	// or a cancelled cleanup looks like a success and the test cannot see the
	// write being lost.
	if err := ctx.Err(); err != nil {
		s.abandonedUpdates++
		return err
	}
	if s.onUpdate != nil {
		s.onUpdate()
	}
	if s.updateErrFor != nil {
		if err := s.updateErrFor(b); err != nil {
			return err
		}
	}
	// A shallow copy, not the caller's own pointer: the real store writes
	// whatever the caller held at the moment of the call, and every handler
	// under test keeps mutating its own *bookingstore.Booking afterward (clearing
	// RefundIntentAt beside paymentStatusAfter, among others). Recording the
	// live pointer would let a later in-memory mutation silently overwrite
	// what a test believes it already asserted on — the exact
	// mutation-testing false negative this harness must not produce.
	snapshot := *b
	s.updated = append(s.updated, &snapshot)
	return nil
}

// The rest of Store is what other domains read this one through and what the
// scheduled sweeps drive. The handler suite does not exercise them, so they
// answer the zero value — except the four the sweeps use, which a test seeds
// through the fields above them.
//
// They are stubbed rather than left off the interface because Store is what
// cmd/api hands the service, and a stub that cannot stand in for the real
// store would only prove the fixture compiles.

func (s *stubStore) GetByClient(context.Context, uuid.UUID, uuid.UUID, int) ([]*bookingstore.Booking, error) {
	return nil, nil
}

func (s *stubStore) GetBookedSlotsByCourtIDs(context.Context, []uuid.UUID, time.Time) ([]bookingstore.BookedSpan, error) {
	return s.booked, nil
}

func (s *stubStore) BookedSpansBetween(context.Context, []uuid.UUID, time.Time, time.Time) ([]bookingstore.BookedSpan, error) {
	return s.booked, nil
}

// SeriesOccurrences answers from occurrencesFn, which a series test wires to
// the stub series store; without one nothing is held by a series.
func (s *stubStore) SeriesOccurrences(_ context.Context, complexID *uuid.UUID, courtIDs []uuid.UUID, from, to time.Time) ([]bookingstore.SeriesOccurrence, error) {
	if s.occurrencesFn == nil {
		return nil, nil
	}
	return s.occurrencesFn(complexID, courtIDs, from, to), nil
}

// EventOccupancies answers from eventsFn, which an open-play event test wires;
// without one nothing is held by an event.
func (s *stubStore) EventOccupancies(_ context.Context, complexID *uuid.UUID, courtIDs []uuid.UUID, from, to time.Time) ([]bookingstore.EventOccupancy, error) {
	if s.eventsFn == nil {
		return nil, nil
	}
	return s.eventsFn(complexID, courtIDs, from, to), nil
}

func (s *stubStore) HasActiveBookings(context.Context, uuid.UUID) (bool, error) { return false, nil }
func (s *stubStore) HasBookingsOtherThanUnpaidHolds(context.Context, uuid.UUID) (bool, error) {
	return false, nil
}

func (s *stubStore) HasActiveBookingsByCourt(context.Context, uuid.UUID) (bool, error) {
	return false, nil
}

func (s *stubStore) CancelFutureByComplex(context.Context, uuid.UUID) error { return nil }

func (s *stubStore) GetDashboardStats(context.Context, uuid.UUID, time.Time) (*bookingstore.DashboardStats, error) {
	return nil, nil
}

func (s *stubStore) GetUpcomingToday(context.Context, uuid.UUID, time.Time, string, int) ([]*bookingstore.Booking, error) {
	return nil, nil
}

func (s *stubStore) GetPaymentSummary(context.Context, uuid.UUID, time.Time) (*bookingstore.PaymentSummary, error) {
	return nil, nil
}

func (s *stubStore) GetDayMoneyTotals(context.Context, uuid.UUID, time.Time) (*bookingstore.DayMoneyTotals, error) {
	return nil, nil
}

func (s *stubStore) GetRevenueByDay(context.Context, uuid.UUID, time.Time, time.Time) ([]bookingstore.RevenueDataPoint, error) {
	return nil, nil
}

func (s *stubStore) GetOccupancyByHourDay(context.Context, uuid.UUID, time.Time, time.Time) ([]bookingstore.OccupancyDataPoint, error) {
	return nil, nil
}

func (s *stubStore) GetRefundIntentOrphans(context.Context, time.Duration, int) ([]*bookingstore.Booking, error) {
	return nil, nil
}

func (s *stubStore) ClaimRefundIntent(context.Context, uuid.UUID, time.Time) error { return nil }

func (s *stubStore) ClearRefundIntent(context.Context, uuid.UUID) error { return nil }
func (s *stubStore) MarkRefundIntent(context.Context, uuid.UUID) error  { return nil }
func (s *stubStore) SetRefundIntentCause(context.Context, uuid.UUID, string) error {
	return nil
}

// GetForReminder2hEnriched and GetExpiredPendingEnriched answer with whatever
// the test seeded, so the two sweeps can be driven end to end; reminderErr and
// expiredErr stand in for the database being unavailable, the arm each sweep
// gives up on.
func (s *stubStore) GetForReminder2hEnriched(_ context.Context, now time.Time) ([]*bookingstore.CronBooking, error) {
	s.reminderClocks = append(s.reminderClocks, now)
	if s.reminderErr != nil {
		return nil, s.reminderErr
	}
	return s.dueForReminder, nil
}

func (s *stubStore) MarkReminderSent2h(_ context.Context, id uuid.UUID) error {
	if s.markSentErr != nil {
		return s.markSentErr
	}
	s.markedSent = append(s.markedSent, id)
	return nil
}

func (s *stubStore) GetExpiredPendingEnriched(_ context.Context, expiry time.Duration) ([]*bookingstore.CronBooking, error) {
	s.expiryWindows = append(s.expiryWindows, expiry)
	if s.expiredErr != nil {
		return nil, s.expiredErr
	}
	return s.expiredPending, nil
}

// ExpireHold is Update that also records the booking as cancelled by hold
// expiry, the way the real transaction writes both rows.
func (s *stubStore) ExpireHold(ctx context.Context, b *bookingstore.Booking) error {
	if err := s.Update(ctx, b); err != nil {
		return err
	}
	s.holdExpired = append(s.holdExpired, b.ID)
	return nil
}

// CancelReleasedCheckout is UpdateIfUnchanged that also records the booking
// as released by its visitor, the way the real transaction writes both rows.
func (s *stubStore) CancelReleasedCheckout(ctx context.Context, b *bookingstore.Booking) error {
	if err := s.UpdateIfUnchanged(ctx, b); err != nil {
		return err
	}
	s.checkoutReleased = append(s.checkoutReleased, b.ID)
	return nil
}

// ExtendHold records the booking whose hold was kept live.
func (s *stubStore) ExtendHold(_ context.Context, bookingID, _ uuid.UUID, liveFor, _ time.Duration) error {
	s.holdExtended = append(s.holdExtended, bookingID)
	if s.holdExtendedFor == nil {
		s.holdExtendedFor = map[uuid.UUID]time.Duration{}
	}
	s.holdExtendedFor[bookingID] = liveFor
	return nil
}

// PaymentsLapsingSoon answers lapsingSoon.
func (s *stubStore) PaymentsLapsingSoon(_ context.Context, _, _, _ time.Duration, _ int) ([]*bookingstore.CronBooking, error) {
	return s.lapsingSoon, nil
}

// ExpiredHoldsToReconcile answers expiredToReconcile minus the bookings
// already marked reconciled or past the failure bound, as the query filters.
func (s *stubStore) ExpiredHoldsToReconcile(_ context.Context, _ time.Duration, limit, maxFailures int) ([]*bookingstore.CronBooking, error) {
	var out []*bookingstore.CronBooking
	for _, b := range s.expiredToReconcile {
		if slices.Contains(s.holdReconciled, b.ID) || s.holdFailures[b.ID] >= maxFailures {
			continue
		}
		b.HoldReconcileFailures = s.holdFailures[b.ID]
		out = append(out, b)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func (s *stubStore) MarkHoldReconciled(_ context.Context, id uuid.UUID) error {
	s.holdReconciled = append(s.holdReconciled, id)
	return nil
}

func (s *stubStore) RecordHoldReconcileFailure(_ context.Context, id uuid.UUID) (int, error) {
	if s.holdFailures == nil {
		s.holdFailures = map[uuid.UUID]int{}
	}
	s.holdFailures[id]++
	return s.holdFailures[id], nil
}

func (s *stubStore) GetUnpaidPublicPendingEnriched(_ context.Context, complexID uuid.UUID) ([]*bookingstore.CronBooking, error) {
	s.unpaidHoldsAsked = append(s.unpaidHoldsAsked, complexID)
	return s.unpaidHolds, nil
}

func (s *stubStore) CompletePastBookings(context.Context) ([]uuid.UUID, error) {
	s.completeCalls++
	return s.completed, s.completeErr
}

type stubClients struct {
	client               *clientstore.Client
	err                  error
	created              []string
	noShows              []uuid.UUID
	updated              []*clientstore.Client
	allowNameUpdateCalls []bool
	// byPhone is what GetByPhone finds; nil answers ErrRecordNotFound.
	byPhone      *clientstore.Client
	phoneLookups []string
}

func (s *stubClients) GetByPhone(_ context.Context, _ uuid.UUID, phone string) (*clientstore.Client, error) {
	s.phoneLookups = append(s.phoneLookups, phone)
	if s.err != nil {
		return nil, s.err
	}
	if s.byPhone == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.byPhone, nil
}

func (s *stubClients) GetByID(context.Context, uuid.UUID) (*clientstore.Client, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.client == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.client, nil
}

// allowNameUpdate is recorded rather than acted on: the stub always hands
// back whatever s.client already holds, and it is the real clientstore.Store's SQL
// (internal/data/clients.go) that the R1-client-name-overwrite fix actually
// lives in. Recording it here is what lets a test confirm which value its
// caller passed — the whole point of the fix is that create.go and public.go
// must not pass the same one.
func (s *stubClients) GetOrCreate(_ context.Context, _ uuid.UUID, firstName, _, phone, _ string, allowNameUpdate bool) (*clientstore.Client, error) {
	if s.err != nil {
		return nil, s.err
	}
	s.created = append(s.created, phone)
	s.allowNameUpdateCalls = append(s.allowNameUpdateCalls, allowNameUpdate)
	if s.client != nil {
		return s.client, nil
	}
	return &clientstore.Client{ID: uuid.New(), FirstName: firstName, Phone: phone}, nil
}

func (s *stubClients) Update(_ context.Context, c *clientstore.Client) error {
	s.updated = append(s.updated, c)
	return nil
}

func (s *stubClients) IncrementNoShows(_ context.Context, id uuid.UUID) error {
	s.noShows = append(s.noShows, id)
	return nil
}

type stubComplexes struct {
	complex   *complexstore.Complex
	schedules []*complexstore.Schedule
	err       error
	// refreshErr fails RefreshMPCredentials, standing in for the complex
	// module being unable to renew the seller's credentials.
	refreshErr error
	// refreshedToken is the access token a successful refresh hands back.
	refreshedToken string

	// refreshes records every refresh asked for, so a test can assert the
	// checkout delegated it, and with which stale token, rather than trusting
	// the caller reached it.
	refreshes []mpRefreshRequest
}

// mpRefreshRequest is one call to RefreshMPCredentials.
type mpRefreshRequest struct {
	complexID  uuid.UUID
	staleToken string
}

func (s *stubComplexes) GetByID(context.Context, uuid.UUID) (*complexstore.Complex, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.complex == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.complex, nil
}

func (s *stubComplexes) GetSchedules(context.Context, uuid.UUID) ([]*complexstore.Schedule, error) {
	return s.schedules, nil
}

func (s *stubComplexes) RefreshMPCredentials(_ context.Context, complexID uuid.UUID, staleToken string) (string, error) {
	s.refreshes = append(s.refreshes, mpRefreshRequest{complexID: complexID, staleToken: staleToken})
	token := s.refreshedToken
	if token == "" {
		token = "refreshed"
	}
	if s.refreshErr != nil {
		return token, s.refreshErr
	}
	return token, nil
}

type stubCourts struct {
	court *courtstore.Court
	// all is what GetByComplex answers: the courts of the complex.
	all    []*courtstore.Court
	prices []*courtstore.CourtPrice
	// blocked is what the owner has taken off sale, keyed by date so a stub
	// that returns the same list for every day cannot make a test pass on a
	// date the block does not cover.
	blocked map[string][]*courtstore.BlockedSlot
	// blockedErr fails the read, standing in for the database being
	// unavailable while a write path is deciding whether the hours are on
	// sale. A read that cannot fail cannot prove the caller refuses rather
	// than assuming "not blocked".
	blockedErr error
	// blockedQueries records every lookup, so a test can assert the write path
	// actually asked rather than trusting that it reached the line.
	blockedQueries []blockedQuery
}

// blockedQuery is one call to GetBlockedSlots, with the arguments it was made
// with. Discarding them is how a check against the wrong court or the wrong
// date would ship green.
type blockedQuery struct {
	courtID uuid.UUID
	date    string
}

func (s *stubCourts) GetByID(_ context.Context, id uuid.UUID) (*courtstore.Court, error) {
	for _, c := range s.all {
		if c.ID == id {
			return c, nil
		}
	}
	if s.court == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.court, nil
}

func (s *stubCourts) GetByComplex(context.Context, uuid.UUID) ([]*courtstore.Court, error) {
	return s.all, nil
}

func (s *stubCourts) GetPrices(context.Context, uuid.UUID) ([]*courtstore.CourtPrice, error) {
	return s.prices, nil
}

// GetBlockedSlots honours ctx for the same reason stubLocks.ReleaseLock does:
// courtstore.Store hands it to queryContext and then to pgx, so a finished caller
// context fails the read rather than answering "nothing is blocked".
func (s *stubCourts) GetBlockedSlots(ctx context.Context, courtID uuid.UUID, date time.Time) ([]*courtstore.BlockedSlot, error) {
	s.blockedQueries = append(s.blockedQueries, blockedQuery{courtID: courtID, date: date.Format("2006-01-02")})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.blockedErr != nil {
		return nil, s.blockedErr
	}
	return s.blocked[date.Format("2006-01-02")], nil
}

// GetBlockedSlotsByComplex answers every blocked slot filed from dateFrom to
// dateTo, whatever court it is on.
func (s *stubCourts) GetBlockedSlotsByComplex(ctx context.Context, _ uuid.UUID, dateFrom, dateTo time.Time) ([]*courtstore.BlockedSlot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.blockedErr != nil {
		return nil, s.blockedErr
	}
	var out []*courtstore.BlockedSlot
	for _, slots := range s.blocked {
		for _, b := range slots {
			if !b.Date.Before(dateFrom) && !b.Date.After(dateTo) {
				out = append(out, b)
			}
		}
	}
	return out, nil
}

// block takes hours off sale on a court for one date, the way the owner's
// blocked-slot write would.
func (s *stubCourts) block(courtID uuid.UUID, date time.Time, start, end string) {
	if s.blocked == nil {
		s.blocked = map[string][]*courtstore.BlockedSlot{}
	}
	key := date.Format("2006-01-02")
	s.blocked[key] = append(s.blocked[key], &courtstore.BlockedSlot{
		ID: uuid.New(), CourtID: courtID, Date: date, StartTime: start, EndTime: end,
	})
}

type stubPayments struct {
	payment *paymentstore.Payment
	// ledger overrides ListByBookingID with the booking's full payment history,
	// for a test that needs more than the single row `payment` can represent
	// (e.g. an MP deposit plus a cash balance). Nil falls back to `payment`.
	ledger []*paymentstore.Payment
	// getErr fails GetByBookingID with something other than "no such row",
	// standing in for the database being unavailable while a cancellation is
	// deciding what can be refunded.
	getErr error
	// listErr fails ListByBookingID alone, after any write that came before it.
	listErr   error
	inserted  []*paymentstore.Payment
	confirmed []*paymentstore.Payment
	updated   []*paymentstore.Payment
	// insertAndConfirmErr drives InsertAndConfirmBooking's failure path — the
	// H-15 race and its ErrBookingNotConfirmable sentinel in particular, which
	// a handler test cannot otherwise reach since the real guard lives behind
	// a database transaction this stub never opens.
	insertAndConfirmErr error
	// manualRefundErr fails RecordManualRefund, standing in for the database
	// being unavailable, or for the booking's refund_status no longer reading
	// 'partial' by the time the write locks it.
	manualRefundErr    error
	manualRefundAmount int
	manualRefundCalls  int
}

func (s *stubPayments) Insert(_ context.Context, p *paymentstore.Payment) error {
	p.ID = uuid.New()
	s.inserted = append(s.inserted, p)
	return nil
}

// GetByBookingID honours ctx for the same reason stubLocks.ReleaseLock does:
// paymentstore.Payments hands it to queryContext and then to pgx, so a finished caller
// context fails the read. expireCheckoutPreference starts with this call, and
// whether it survives a disconnected client is exactly what a test has to be
// able to see.
func (s *stubPayments) GetByBookingID(ctx context.Context, _ uuid.UUID) (*paymentstore.Payment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.payment == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.payment, nil
}

func (s *stubPayments) InsertAndConfirmBooking(_ context.Context, p *paymentstore.Payment, _ *bookingstore.Booking) error {
	if s.insertAndConfirmErr != nil {
		return s.insertAndConfirmErr
	}
	s.confirmed = append(s.confirmed, p)
	return nil
}

// ListByBookingID mirrors s.payment, the only row this stub knows about, so
// tests seeding one payment see it in the ledger too. An unseeded stub
// returns nil — an empty ledger, not an error — the same way the real store's
// ListByBookingID does for a booking with no payments. getErr fails this the
// same way it fails GetByBookingID, so a test simulating "the database would
// not answer" reaches whichever of the two lookups a caller now makes.
func (s *stubPayments) ListByBookingID(ctx context.Context, _ uuid.UUID) ([]*paymentstore.Payment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.listErr != nil {
		return nil, s.listErr
	}
	if s.ledger != nil {
		return s.ledger, nil
	}
	if s.payment == nil {
		return nil, nil
	}
	return []*paymentstore.Payment{s.payment}, nil
}

func (s *stubPayments) Update(_ context.Context, p *paymentstore.Payment) error {
	s.updated = append(s.updated, p)
	return nil
}

func (s *stubPayments) RecordManualRefund(_ context.Context, _ uuid.UUID) (int, error) {
	s.manualRefundCalls++
	if s.manualRefundErr != nil {
		return 0, s.manualRefundErr
	}
	return s.manualRefundAmount, nil
}

type stubLocks struct {
	acquireErr error
	// releaseErr fails ReleaseLock and ReleaseHeldLock, standing in for the database
	// refusing to free a held slot. A release that cannot fail cannot prove the
	// caller survives it.
	releaseErr error
	acquired   []string
	// acquiredBy is the holder token each acquire took its lock with, in order.
	acquiredBy []string
	released   []string
	// releasedWith is the holder token each ReleaseHeldLock call presented, in order.
	releasedWith []string
	// refusedHeld is every ReleaseHeldLock that found the slot named for another
	// holder and left it alone.
	refusedHeld []string
	// holderOf is the holder token each slot's live lock currently names.
	holderOf map[string]string
	// abandoned is every release that never reached the database because the
	// context handed to it was already finished.
	abandoned []string
}

// bookingstore.SlotLocks hands its ctx to queryContext and then straight to pgx, so a
// caller context that is already cancelled fails the statement before it reaches
// PostgreSQL — the lock stays. A stub that ignores its ctx cannot tell a release
// that happened from one that was abandoned, and on the disconnect path that is
// the entire question. Honouring ctx.Err() here is what makes the difference
// observable.
func (s *stubLocks) AcquireLock(ctx context.Context, courtID uuid.UUID, date time.Time, startTime, _ string, _ *uuid.UUID, holder string, _ time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.acquireErr != nil {
		return s.acquireErr
	}
	key := slotKey(courtID, date, startTime)
	s.acquired = append(s.acquired, key)
	s.acquiredBy = append(s.acquiredBy, holder)
	if s.holderOf == nil {
		s.holderOf = map[string]string{}
	}
	s.holderOf[key] = holder
	return nil
}

// ReleaseHeldLock is the release a checkout makes. Like the database's DELETE
// ... AND locked_by, it frees the slot only while the lock still names holder;
// a lock taken over since then belongs to another checkout and is left alone.
func (s *stubLocks) ReleaseHeldLock(ctx context.Context, courtID uuid.UUID, date time.Time, startTime, holder string) error {
	key := slotKey(courtID, date, startTime)
	s.releasedWith = append(s.releasedWith, holder)
	if err := ctx.Err(); err != nil {
		s.abandoned = append(s.abandoned, key)
		return err
	}
	if s.releaseErr != nil {
		return s.releaseErr
	}
	if s.holderOf[key] != holder {
		s.refusedHeld = append(s.refusedHeld, key)
		return nil
	}
	delete(s.holderOf, key)
	s.released = append(s.released, key)
	return nil
}

// takeOver stands in for what happens while a checkout waits on MercadoPago: its
// lock's TTL runs out and another checkout takes the slot, so the live lock now
// names a different holder.
func (s *stubLocks) takeOver() {
	for key := range s.holderOf {
		s.holderOf[key] = "another-checkout"
	}
}

func (s *stubLocks) ReleaseLock(ctx context.Context, courtID uuid.UUID, date time.Time, startTime string) error {
	if err := ctx.Err(); err != nil {
		s.abandoned = append(s.abandoned, slotKey(courtID, date, startTime))
		return err
	}
	if s.releaseErr != nil {
		return s.releaseErr
	}
	s.released = append(s.released, slotKey(courtID, date, startTime))
	return nil
}

func slotKey(courtID uuid.UUID, date time.Time, startTime string) string {
	return courtID.String() + "@" + date.Format("2006-01-02") + " " + startTime
}

// expiryAttempt is one call to UpdatePreferenceExpired, and it records who the
// call was made as along with the preference.
//
// The stub used to discard that with `_ string`, which is precisely the kind of
// blind double this suite must not have: the whole question on the credential
// path is *which* party the call was made as, and a stub that throws the
// argument away cannot tell a refusal from a call authenticated as the wrong
// one. mp.Caller is comparable, so a test says which one it expected by
// building it — mp.AsPlatform() or mustSeller. Every attempt is recorded,
// failed ones included, because "did it retry" is not answerable from
// successes alone.
type expiryAttempt struct {
	preferenceID string
	caller       mp.Caller
}

// mustSeller is mp.AsSeller for the tokens a test hard-codes and knows are
// non-empty, so a fixture never quietly builds the unnamed caller the client
// refuses.
func mustSeller(t *testing.T, token string) mp.Caller {
	t.Helper()
	caller, err := mp.AsSeller(token)
	if err != nil {
		t.Fatalf("mp.AsSeller(%q): %v", token, err)
	}
	return caller
}

type stubCheckout struct {
	preference *mp.Preference
	err        error
	// expireErr fails UpdatePreferenceExpired on every attempt, standing in for
	// MercadoPago refusing to close a checkout link that is still live.
	expireErr error
	// expireFailFirst fails only the first attempt, so a retry that succeeds can
	// be told apart from a single call that did.
	expireFailFirst bool
	// onCreate runs inside CreatePreference, before it answers. It is how a test
	// puts something between "the handler called MercadoPago" and "MercadoPago
	// answered" — a client closing the tab, in particular.
	onCreate func()
	created  int
	expired  []string
	// attempts is every call, in order, whatever its outcome.
	attempts []expiryAttempt
	// lastInput records what CreatePreference was actually called with, so a
	// test can assert on the input rather than trusting that the caller built
	// it correctly — the stub used to ignore its argument entirely.
	lastInput mp.CreatePreferenceInput
	// inputs is every CreatePreference call's input, in order, so a test can
	// tell the first attempt's caller from the retry's.
	inputs []mp.CreatePreferenceInput
	// unauthorizedOnce makes the first CreatePreference answer 401, the way
	// MercadoPago answers an expired seller token, and every later one succeed.
	unauthorizedOnce bool
	// searchResults and searchErr answer SearchPaymentsByReference; searches
	// and searchCallers record what it was asked.
	searchResults []mp.Payment
	searchErr     error
	searches      []string
	searchCallers []mp.Caller
	// readErr fails GetPreference; reads records the preference ids it was
	// asked for and readCallers as whom.
	readErr     error
	reads       []string
	readCallers []mp.Caller
	// readClosed answers GetPreference with a link whose expiry has passed:
	// the sweep, or a release, closed it.
	readClosed bool
	// calls is every UpdatePreferenceExpired ("close") and
	// SearchPaymentsByReference ("search") in the order they were made.
	calls []string
}

// GetPreference answers the link of the preference it is asked about, built
// from its id, or fails with readErr.
func (s *stubCheckout) GetPreference(_ context.Context, preferenceID string, caller mp.Caller) (*mp.Preference, error) {
	s.reads = append(s.reads, preferenceID)
	s.readCallers = append(s.readCallers, caller)
	if s.readErr != nil {
		return nil, s.readErr
	}
	pref := &mp.Preference{ID: preferenceID, InitPoint: "https://mp.test/checkout?pref_id=" + preferenceID}
	if s.readClosed {
		pref.Expires = true
		pref.ExpirationDateTo = time.Now().Add(-time.Minute).Format(time.RFC3339)
	}
	return pref, nil
}

func (s *stubCheckout) CreatePreference(_ context.Context, input mp.CreatePreferenceInput) (*mp.Preference, error) {
	s.created++
	s.lastInput = input
	s.inputs = append(s.inputs, input)
	if s.unauthorizedOnce && s.created == 1 {
		return nil, &mp.APIError{StatusCode: http.StatusUnauthorized, Body: "invalid access token"}
	}
	if s.onCreate != nil {
		s.onCreate()
	}
	if s.err != nil {
		return nil, s.err
	}
	if s.preference == nil {
		return &mp.Preference{ID: "pref-1", InitPoint: "https://mp.test/checkout"}, nil
	}
	return s.preference, nil
}

func (s *stubCheckout) UpdatePreferenceExpired(_ context.Context, preferenceID string, caller mp.Caller) error {
	s.attempts = append(s.attempts, expiryAttempt{preferenceID: preferenceID, caller: caller})
	s.calls = append(s.calls, "close")
	if s.expireErr != nil {
		return s.expireErr
	}
	if s.expireFailFirst && len(s.attempts) == 1 {
		return errPreferenceExpiryUnavailable
	}
	s.expired = append(s.expired, preferenceID)
	return nil
}

// SearchPaymentsByReference answers with searchResults, or fails with
// searchErr, and records every reference it was asked about and as whom.
func (s *stubCheckout) SearchPaymentsByReference(_ context.Context, reference string, caller mp.Caller) ([]mp.Payment, error) {
	s.searches = append(s.searches, reference)
	s.calls = append(s.calls, "search")
	s.searchCallers = append(s.searchCallers, caller)
	if s.searchErr != nil {
		return nil, s.searchErr
	}
	return s.searchResults, nil
}

// stubReconciler records the approved payments the expiry sweep handed it.
type stubReconciler struct {
	err        error
	reconciled []string
	// processed, when set, is what the processing behind the hand-over does
	// before it returns (confirm the booking, say); unset, the hand-over only
	// records the payment for processing that has not happened yet.
	processed func(mpPaymentID string)
}

func (s *stubReconciler) ReconcileApprovedPayment(_ context.Context, mpPaymentID string) error {
	s.reconciled = append(s.reconciled, mpPaymentID)
	if s.err == nil && s.processed != nil {
		s.processed(mpPaymentID)
	}
	return s.err
}

// errPreferenceExpiryUnavailable stands in for MercadoPago being unreachable
// for one call — the transient failure a retry exists to survive.
var errPreferenceExpiryUnavailable = errors.New("mercadopago unavailable")

// stubRefunder can answer with any outcome the real refund path can produce. A
// stub that only ever recorded the call is how an endpoint that reported "no
// refund" after every successful one shipped green.
type stubRefunder struct {
	outcome paymentstore.RefundOutcome
	// onRefund runs inside AutoRefundIfPaid, standing in for what happens while
	// the MercadoPago refund call is in flight — the client closing the tab, for
	// one.
	onRefund func()
	refunded []uuid.UUID
	// staffRefunded lists the bookings refunded through AutoRefundStaffCancel.
	staffRefunded []uuid.UUID
}

func (s *stubRefunder) AutoRefundStaffCancel(ctx context.Context, b *bookingstore.Booking) paymentstore.RefundOutcome {
	s.staffRefunded = append(s.staffRefunded, b.ID)
	return s.AutoRefundIfPaid(ctx, b)
}

func (s *stubRefunder) AutoRefundIfPaid(_ context.Context, b *bookingstore.Booking) paymentstore.RefundOutcome {
	s.refunded = append(s.refunded, b.ID)
	if s.onRefund != nil {
		s.onRefund()
	}
	if s.outcome.Result == "" {
		return paymentstore.RefundOutcome{Result: paymentstore.RefundIssued, AmountCentavos: 150_000}
	}
	return s.outcome
}

// freedSlot is one slot a cancellation handed to the freed-slot listener.
type freedSlot struct {
	ComplexID, CourtID uuid.UUID
	Slug               string
	StartsAt, EndsAt   time.Time
}

// stubFreedSlots records every slot a cancellation hands to the listener.
type stubFreedSlots struct {
	slots []freedSlot
}

func (s *stubFreedSlots) SlotCancelled(_ context.Context, _, complexID, courtID uuid.UUID, slug string, startsAt, endsAt time.Time) {
	s.slots = append(s.slots, freedSlot{complexID, courtID, slug, startsAt, endsAt})
}

// stubWaitlist records every slot the booking paths hand to the waitlist.
type stubWaitlist struct {
	freed []waitlist.Freed
}

func (w *stubWaitlist) SlotFreed(_ context.Context, f waitlist.Freed) { w.freed = append(w.freed, f) }

type stubNotifier struct {
	confirmed       []notifications.BookingConfirmation
	cancelled       []notifications.Cancellation
	reminders       []notifications.Reminder
	seriesCreated   []notifications.SeriesCreation
	seriesCancelled []notifications.SeriesCancellation
	seriesDatesLost []notifications.SeriesDatesLost
	noShows         []notifications.NoShow
	receipts        []notifications.PaymentReceipt
	refunds         []notifications.Refund
	// reminderErr is what ReminderDue returns instead of queueing, as when the
	// queue refuses the insert.
	reminderErr error
}

func (s *stubNotifier) ReminderDue(r notifications.Reminder) error {
	if s.reminderErr != nil {
		return s.reminderErr
	}
	s.reminders = append(s.reminders, r)
	return nil
}

func (s *stubNotifier) BookingConfirmed(c notifications.BookingConfirmation) error {
	s.confirmed = append(s.confirmed, c)
	return nil
}

func (s *stubNotifier) BookingCancelled(c notifications.Cancellation) error {
	s.cancelled = append(s.cancelled, c)
	return nil
}

func (s *stubNotifier) SeriesCreated(c notifications.SeriesCreation) {
	s.seriesCreated = append(s.seriesCreated, c)
}

func (s *stubNotifier) SeriesCancelled(c notifications.SeriesCancellation) {
	s.seriesCancelled = append(s.seriesCancelled, c)
}

func (s *stubNotifier) SeriesDatesLost(c notifications.SeriesDatesLost) {
	s.seriesDatesLost = append(s.seriesDatesLost, c)
}

func (s *stubNotifier) BookingNoShow(n notifications.NoShow) { s.noShows = append(s.noShows, n) }

func (s *stubNotifier) PaymentReceived(r notifications.PaymentReceipt) {
	s.receipts = append(s.receipts, r)
}

func (s *stubNotifier) DepositRefunded(r notifications.Refund) error {
	s.refunds = append(s.refunds, r)
	return nil
}

type stubBroadcaster struct{ published []uuid.UUID }

func (s *stubBroadcaster) PublishBookingChanged(id uuid.UUID) { s.published = append(s.published, id) }

type stubRecorder struct{ entries []audit.Entry }

func (s *stubRecorder) Record(e audit.Entry) { s.entries = append(s.entries, e) }

// stubLinkResolver stands in for the booking-link-token store's
// ResolveBooking method (LinkResolver). Like stubStore.GetByID before it, it
// ignores the presented token and answers from whatever booking (and expiry)
// the test configured — a test that wants to assert on the presented token
// itself sets validToken and checks it explicitly.
//
// expiresAt defaults to far in the future when unset, so a test that does not
// care about token expiry gets the same "always resolves" behavior the old
// GetByID-based stub gave every public-route test before this credential
// swap.
type stubLinkResolver struct {
	booking    *bookingstore.Booking
	expiresAt  time.Time
	err        error
	validToken string
	resolved   []string
}

func (s *stubLinkResolver) ResolveBooking(_ context.Context, token string) (*bookingstore.Booking, time.Time, error) {
	s.resolved = append(s.resolved, token)
	if s.err != nil {
		return nil, time.Time{}, s.err
	}
	if s.validToken != "" && token != s.validToken {
		return nil, time.Time{}, data.ErrRecordNotFound
	}
	if s.booking == nil {
		return nil, time.Time{}, data.ErrRecordNotFound
	}
	expiresAt := s.expiresAt
	if expiresAt.IsZero() {
		expiresAt = time.Now().Add(100 * 365 * 24 * time.Hour)
	}
	return s.booking, expiresAt, nil
}

// stubLinkTokens stands in for the scheduled half of the booking-link tokens:
// the reminder's own mint and the terminal-token sweep. A mint that cannot fail
// is how a reminder that silently stopped carrying a cancel link would ship
// green.
type stubLinkTokens struct {
	mintErr   error
	deleteErr error

	minted    []uuid.UUID
	retention []time.Duration
}

func (s *stubLinkTokens) Mint(_ context.Context, bookingID uuid.UUID, _ time.Time) (string, error) {
	if s.mintErr != nil {
		return "", s.mintErr
	}
	s.minted = append(s.minted, bookingID)
	return "stub-reminder-token-" + bookingID.String(), nil
}

func (s *stubLinkTokens) DeleteExpiredTerminal(_ context.Context, retention time.Duration) error {
	s.retention = append(s.retention, retention)
	return s.deleteErr
}

type fixture struct {
	handler      *Handler
	service      *Service
	store        *stubStore
	clients      *stubClients
	complexes    *stubComplexes
	courts       *stubCourts
	payments     *stubPayments
	locks        *stubLocks
	checkout     *stubCheckout
	refunds      *stubRefunder
	reconciler   *stubReconciler
	linkResolver *stubLinkResolver
	linkTokens   *stubLinkTokens
	notify       *stubNotifier
	waitlist     *stubWaitlist
	freedSlots   *stubFreedSlots
	realtime     *stubBroadcaster
	audit        *stubRecorder
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	f := &fixture{
		store: &stubStore{}, clients: &stubClients{}, complexes: &stubComplexes{},
		courts: &stubCourts{}, payments: &stubPayments{}, locks: &stubLocks{},
		checkout: &stubCheckout{}, refunds: &stubRefunder{}, reconciler: &stubReconciler{},
		linkResolver: &stubLinkResolver{}, linkTokens: &stubLinkTokens{},
		notify: &stubNotifier{}, waitlist: &stubWaitlist{}, freedSlots: &stubFreedSlots{}, realtime: &stubBroadcaster{}, audit: &stubRecorder{},
	}
	// The production log bridge, so a test that binds a Sentry client sees
	// every event a failure produces: the alert and any bridged log line.
	logger := slog.New(sentryx.NewHandler(slog.NewTextHandler(&bytes.Buffer{}, nil), sentry.CurrentHub()))
	f.service = NewService(Dependencies{
		Facade: NewFacade(f.store),
		Store:  f.store, Clients: f.clients, Complexes: f.complexes, Courts: f.courts,
		Payments: f.payments, Locks: f.locks, Checkout: f.checkout,
		Refunds: f.refunds, LinkResolver: f.linkResolver, LinkTokens: f.linkTokens,
		Notify: f.notify, Realtime: f.realtime, Audit: f.audit,
		Logger:     logger,
		Run:        func(fn func()) { fn() },
		Waitlist:   f.waitlist,
		FreedSlots: f.freedSlots,
		Reconciler: f.reconciler,
	}, Config{
		PublicURL: "https://vibe.test", BackendURL: "https://api.vibe.test",
		Environment: "test", GracePeriod: 15 * time.Minute,
		PaymentExpiry: 15 * time.Minute, SlotLockTTL: 15 * time.Minute,
		LinkTokenBuffer: 24 * time.Hour,
	})
	f.handler = NewHandler(f.service, nil, false, httpx.NewResponder(logger), logger, httpx.TrustedProxies{})
	f.store.payments = f.payments
	f.service.SetHoldExpiries(f.store)
	return f
}

// ownerRequest builds a request from the complex's authenticated owner.
func ownerRequest(t *testing.T, method, target string, complexID uuid.UUID, params map[string]string, body string) *http.Request {
	t.Helper()

	var r *http.Request
	if body == "" {
		r = httptest.NewRequestWithContext(t.Context(), method, target, nil)
	} else {
		r = httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}

	r = httpx.ContextSetUser(r, &authstore.User{ID: uuid.New(), Role: "owner"})
	r = httpx.ContextSetComplex(r, &complexstore.Complex{ID: complexID, CancellationHours: 24})

	for k, v := range params {
		r.SetPathValue(k, v)
	}
	return r
}

func publicRequest(t *testing.T, method, target, body string) *http.Request {
	t.Helper()
	if body == "" {
		return httptest.NewRequestWithContext(t.Context(), method, target, nil)
	}
	r := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("body is not valid JSON: %v\n%s", err, w.Body.String())
	}
	return out
}

// futureBooking returns a confirmed booking a week out.
func futureBooking(complexID uuid.UUID) *bookingstore.Booking {
	date := timezone.Day(time.Now().In(timezone.Argentina).AddDate(0, 0, 7))
	startsAt := slots.At(date, "18:00")
	return &bookingstore.Booking{
		ID: uuid.New(), ComplexID: complexID, ClientID: uuid.New(), CourtID: uuid.New(),
		Status: "confirmed", CollectionStatus: bookingstore.CollectionStatusDepositPaid,
		RefundStatus: bookingstore.RefundStatusNone, Price: 500_000,
		Date:      date,
		StartTime: "18:00", DurationMinutes: 90, CreatedAt: time.Now(),
		// The span the store reads off bookings.span. Every payload's
		// starts_at/ends_at come from these, so a fixture that left them zero
		// would assert on the year one.
		StartsAt: startsAt,
		EndsAt:   startsAt.Add(90 * time.Minute),
	}
}
