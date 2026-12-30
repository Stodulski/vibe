package events

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	"github.com/stodulski/vibe-server/internal/data"
	eventstore "github.com/stodulski/vibe-server/internal/events/store"
	"github.com/stodulski/vibe-server/internal/httpx"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
	"github.com/stodulski/vibe-server/internal/slots"
	"github.com/stodulski/vibe-server/internal/sports"
	"github.com/stodulski/vibe-server/internal/timezone"
)

// Limits of an event, mirrored by the schema's CHECK constraints.
const (
	MinDurationMinutes = 30
	MaxDurationMinutes = 720
	MaxCapacity        = 500
	// MaxPrice bounds a price per person in centavos: far above any real event
	// and far below int32, so a typo cannot reach MercadoPago.
	MaxPrice = 100_000_000
	// HorizonDays is how far ahead an event may be published, the booking horizon.
	HorizonDays = 365
	// MaxNameLength is the longest event name.
	MaxNameLength = 100
)

// modalities are the modalities an event can carry.
var modalities = []string{ModalityMen, ModalityWomen, ModalityMixed}

// optionalLevel is nil for a level bound the event does not have.
func optionalLevel(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
}

var allowedSports = []string{"padel", "tennis", "soccer", "basketball", "volleyball", "hockey", "pickleball"}

// CreateInput is an owner publishing an event.
type CreateInput struct {
	Name  string
	Sport string
	// Modality is men, women or mixed. LevelMin and LevelMax bound the level range
	// a participant must sit in, LevelMin being the strongest (lowest number); both
	// or neither, zero for none.
	Modality string
	LevelMin int
	LevelMax int
	// Date is the day the event starts on, midnight UTC like a parsed request date.
	Date      time.Time
	StartTime string
	// EndTime is when the event ends; earlier than or equal to StartTime means the
	// event runs past midnight.
	EndTime string
	// CourtIDs are the courts the event holds; empty means every active court.
	CourtIDs []uuid.UUID
	Capacity int
	// Price is centavos per person.
	Price int
}

// durationOf is the minutes from start to end on the wall-clock, past midnight
// when end is not after start.
func durationOf(start, end string) int {
	s, _ := time.Parse("15:04", start) //nolint:errcheck // both validated by slots.ValidFormat before
	e, _ := time.Parse("15:04", end)   //nolint:errcheck // see above
	if !e.After(s) {
		e = e.Add(24 * time.Hour)
	}
	return int(e.Sub(s) / time.Minute)
}

// sportPadel is the one sport whose open play has a modality and a level range.
const sportPadel = "padel"

// onlyPadelLevels is the refusal of a level range on open play of another sport.
const onlyPadelLevels = "only padel open play takes a level range; other sports take a modality alone"

// validate checks the shape of an event, field by field.
func (in *CreateInput) validate(now time.Time) map[string]string {
	errs := map[string]string{}
	if in.Sport == "" {
		in.Sport = sportPadel
	}
	in.validateName(errs)
	in.validateTraits(errs)
	if !slices.Contains(allowedSports, in.Sport) {
		errs["sport"] = "must be a supported sport"
	}
	if in.Capacity < 1 || in.Capacity > MaxCapacity {
		errs["capacity"] = fmt.Sprintf("must be between 1 and %d", MaxCapacity)
	}
	if in.Price <= 0 || in.Price > MaxPrice {
		errs["price"] = "must be a positive amount in centavos"
	}
	in.validateWindow(errs, now)
	return errs
}

// validateName trims the name, or composes it from the sport when none is given:
// the name is optional, and an event given none is named after its sport.
func (in *CreateInput) validateName(errs map[string]string) {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		in.Name = "Cancha abierta de " + sports.Lowercase(in.Sport)
	case len([]rune(in.Name)) > MaxNameLength:
		errs["name"] = fmt.Sprintf("must be between 1 and %d characters", MaxNameLength)
	}
}

// validateTraits checks the modality, which every sport's open play may take, and the
// level range, which only padel takes: another sport's event refuses it.
func (in *CreateInput) validateTraits(errs map[string]string) {
	// An empty modality is an event open to everyone, as every event was before
	// modalities existed: an app not yet updated keeps creating events. The owner
	// app always sends one.
	if in.Modality != "" && !slices.Contains(modalities, in.Modality) {
		errs["modality"] = "must be men, women or mixed"
	}
	if in.Sport != sportPadel {
		if in.LevelMin != 0 {
			errs["level_min"] = onlyPadelLevels
		}
		if in.LevelMax != 0 {
			errs["level_max"] = onlyPadelLevels
		}
		return
	}
	switch {
	case (in.LevelMin == 0) != (in.LevelMax == 0):
		errs["level_max"] = "level_min and level_max must be set together"
	case in.LevelMin != 0 && (in.LevelMin < MinLevel || in.LevelMin > MaxLevel || in.LevelMax < MinLevel || in.LevelMax > MaxLevel):
		errs["level_min"] = fmt.Sprintf("levels must be between %d and %d", MinLevel, MaxLevel)
	case in.LevelMin > in.LevelMax:
		errs["level_max"] = "must be at least level_min, the strongest level"
	}
}

// validateWindow checks the start and end times, the length they make and the day.
// A malformed time stops the check: the length and the day mean nothing without it.
func (in *CreateInput) validateWindow(errs map[string]string, now time.Time) {
	if !slots.ValidFormat(in.StartTime) {
		errs["start_time"] = "must be in HH:MM format (00:00-23:59)"
	}
	if !slots.ValidFormat(in.EndTime) {
		errs["end_time"] = "must be in HH:MM format (00:00-23:59)"
	}
	if errs["start_time"] != "" || errs["end_time"] != "" {
		return
	}
	if d := durationOf(in.StartTime, in.EndTime); d < MinDurationMinutes || d > MaxDurationMinutes {
		errs["end_time"] = fmt.Sprintf("the event must last between %d minutes and %d hours", MinDurationMinutes, MaxDurationMinutes/60)
	}
	today := timezone.Day(now.In(timezone.Argentina))
	date := timezone.Day(in.Date)
	switch {
	case date.Before(today):
		errs["date"] = "must not be in the past"
	case date.After(today.AddDate(0, 0, HorizonDays)):
		errs["date"] = fmt.Sprintf("must be within %d days", HorizonDays)
	case !slots.At(date, in.StartTime).After(now):
		errs["start_time"] = "must be in the future"
	}
}

// courtsFor resolves the courts an event holds: the ones asked for, which must
// be this complex's active courts, or every active court when none is named.
func (s *Service) courtsFor(ctx context.Context, complexID uuid.UUID, asked []uuid.UUID) (ids []uuid.UUID, names map[uuid.UUID]string, err error) {
	all, err := s.courts.GetByComplex(ctx, complexID)
	if err != nil {
		return nil, nil, err
	}
	names = map[uuid.UUID]string{}
	var active []*courtstore.Court
	for _, c := range all {
		if c.IsActive {
			active = append(active, c)
			names[c.ID] = c.Name
		}
	}
	if len(active) == 0 {
		return nil, nil, &ValidationError{Errors: map[string]string{"court_ids": "the complex has no active courts"}}
	}
	if len(asked) == 0 {
		for _, c := range active {
			ids = append(ids, c.ID)
		}
		return ids, names, nil
	}
	for _, id := range asked {
		if _, ok := names[id]; !ok {
			return nil, nil, &ValidationError{Errors: map[string]string{"court_ids": "every court must be an active court of this complex"}}
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, names, nil
}

// Create publishes an event: it validates the shape, resolves the courts, and
// refuses with a ConflictError naming what already holds the hours when anything
// does. Nothing is written in that case.
func (s *Service) Create(ctx context.Context, complex *complexstore.Complex, actor Actor, in CreateInput) (*eventstore.Event, error) {
	if actor.UserID == nil {
		return nil, ErrNoActor
	}
	if errs := in.validate(time.Now()); len(errs) > 0 {
		return nil, &ValidationError{Errors: errs}
	}
	courtIDs, names, err := s.courtsFor(ctx, complex.ID, in.CourtIDs)
	if err != nil {
		return nil, err
	}

	var modality *string
	if in.Modality != "" {
		modality = &in.Modality
	}
	ev := &eventstore.Event{
		ComplexID: complex.ID, Name: in.Name, Sport: in.Sport, Date: timezone.Day(in.Date),
		StartTime: in.StartTime, DurationMinutes: durationOf(in.StartTime, in.EndTime),
		Capacity: in.Capacity, Price: in.Price, CreatedBy: *actor.UserID,
		Modality: modality, LevelMin: optionalLevel(in.LevelMin), LevelMax: optionalLevel(in.LevelMax),
	}
	if err := s.store.CreateEvent(ctx, ev, courtIDs); err != nil {
		var held *eventstore.ConflictError
		if errors.As(err, &held) {
			return nil, &ConflictError{Message: conflictMessage(held, names)}
		}
		return nil, err
	}
	created, err := s.store.GetEvent(ctx, ev.ID)
	if err != nil {
		return nil, err
	}
	s.realtime.PublishBookingChanged(complex.ID)
	s.record(actor, complex.ID, "create", entityEvent, created.ID, created)
	return created, nil
}

const entityEvent = "open_play_event"

// conflictMessage names what holds the event's hours, and where.
func conflictMessage(c *eventstore.ConflictError, names map[uuid.UUID]string) string {
	court := names[c.CourtID]
	switch c.Reason {
	case eventstore.ConflictBooking:
		return fmt.Sprintf("a booking already holds those hours on %s", court)
	case eventstore.ConflictBlocked:
		return fmt.Sprintf("those hours are blocked on %s", court)
	case eventstore.ConflictFixed:
		return fmt.Sprintf("a fixed weekly booking (turno fijo) holds those hours on %s", court)
	case eventstore.ConflictMatch:
		return fmt.Sprintf("a tournament match already holds those hours on %s", court)
	case eventstore.ConflictOnlineHold:
		return httpx.OnlineHoldMessage(c.FreesAt)
	default:
		return fmt.Sprintf("another event already holds those hours on %s", court)
	}
}

// List returns the events of the complex whose date is in [from, to], cancelled
// ones included, soonest first.
func (s *Service) List(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]*eventstore.Event, error) {
	return s.store.ListEvents(ctx, complexID, from, to, true)
}

// Detail is an event with its participants.
type Detail struct {
	Event        *eventstore.Event
	Participants []*eventstore.RegistrationRow
}

// Get returns one event of the complex with every registration that held a spot
// or carries money. An event of another complex is not found.
func (s *Service) Get(ctx context.Context, complexID, eventID uuid.UUID) (*Detail, error) {
	ev, err := s.ownedEvent(ctx, complexID, eventID)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListRegistrations(ctx, ev.ID, true)
	if err != nil {
		return nil, err
	}
	return &Detail{Event: ev, Participants: rows}, nil
}

// ownedEvent is an open-play event of the complex. The sign-up container of a
// tournament category is not one: those routes never reach it.
func (s *Service) ownedEvent(ctx context.Context, complexID, eventID uuid.UUID) (*eventstore.Event, error) {
	ev, err := s.AnyEvent(ctx, complexID, eventID)
	if err != nil {
		return nil, err
	}
	if ev.TournamentID != nil {
		return nil, data.ErrRecordNotFound
	}
	return ev, nil
}

// AnyEvent is ownedEvent that also returns a tournament category's container.
// The tournaments domain uses it for its own events.
func (s *Service) AnyEvent(ctx context.Context, complexID, eventID uuid.UUID) (*eventstore.Event, error) {
	ev, err := s.store.GetEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if ev.ComplexID != complexID {
		return nil, data.ErrRecordNotFound
	}
	return ev, nil
}

// Refund is what became of one paid participant's money when an event was
// cancelled.
type Refund struct {
	RegistrationID uuid.UUID
	Outcome        paymentstore.RefundOutcome
}

// CancelResult is a cancelled event and the refund of each paid participant.
type CancelResult struct {
	Event   *eventstore.Event
	Refunds []Refund
}

// Cancel cancels an event: its courts go back on sale and every registration
// ends at once, then each paid participant is refunded through MercadoPago and
// told. Participants still paying lose their hold; a payment that lands for one
// is refunded when it arrives (see payments.processRegistrationPayment), or when
// the hold sweep finds it if its webhook never did.
//
// A refund that cannot finish now stays queued for the retry job, and a refund
// the request never got to start (a crash after the cancellation committed) is
// found by SweepUnrefunded.
func (s *Service) Cancel(ctx context.Context, complex *complexstore.Complex, actor Actor, eventID uuid.UUID, reason *string) (*CancelResult, error) {
	if _, err := s.ownedEvent(ctx, complex.ID, eventID); err != nil {
		return nil, err
	}
	return s.CancelAny(ctx, complex, actor, eventID, reason)
}

// CancelAny is Cancel for any event of the complex, a tournament category's
// container included: the tournaments domain cancels its categories through it.
func (s *Service) CancelAny(ctx context.Context, complex *complexstore.Complex, actor Actor, eventID uuid.UUID, reason *string) (*CancelResult, error) {
	if actor.UserID == nil {
		return nil, ErrNoActor
	}
	if _, err := s.AnyEvent(ctx, complex.ID, eventID); err != nil {
		return nil, err
	}
	cancelled, owed, err := s.store.CancelEvent(ctx, eventID, *actor.UserID, reason)
	if err != nil {
		if errors.Is(err, eventstore.ErrEventNotActive) {
			return nil, &StateError{Message: "the event is already cancelled"}
		}
		return nil, err
	}
	s.realtime.PublishBookingChanged(complex.ID)
	s.record(actor, complex.ID, "cancel", entityEvent, cancelled.ID, cancelled)

	// The refunds run on their own context: the owner closing the tab must not
	// leave half the participants unrefunded.
	rctx := context.WithoutCancel(ctx)
	result := &CancelResult{Event: cancelled}
	for _, regID := range owed {
		result.Refunds = append(result.Refunds, s.refundCancelledRegistration(rctx, complex, cancelled, regID))
	}
	return result, nil
}

// refundCancelledRegistration refunds one paid participant of a cancelled event
// and sends them the notice.
func (s *Service) refundCancelledRegistration(ctx context.Context, complex *complexstore.Complex, ev *eventstore.Event, regID uuid.UUID) Refund {
	outcome := s.payments.RefundRegistration(ctx, regID)
	reg, err := s.store.GetRegistration(ctx, regID)
	if err != nil {
		s.logger.Error("event cancel: cannot read the registration to notify it", "error", err, "registration_id", regID)
		return Refund{RegistrationID: regID, Outcome: outcome}
	}
	s.notifyCancelled(reg, ev, complex, true, outcome)
	return Refund{RegistrationID: regID, Outcome: outcome}
}

// Withdraw is the owner taking one participant out of an open-play event: their
// spot ends as the owner's, whatever they paid is refunded in full regardless of
// the cancellation window (owner rule A9), and they are told with the owner's
// cancellation notice. A spot not paid yet is asked about by the hold sweep
// later, like a cancelled event's. The owner is not told of their own action. It is refused
// once the event has started.
func (s *Service) Withdraw(ctx context.Context, complex *complexstore.Complex, actor Actor, eventID, registrationID uuid.UUID) (*Refund, error) {
	ev, err := s.ownedEvent(ctx, complex.ID, eventID)
	if err != nil {
		return nil, err
	}
	if !timezone.Now().Before(ev.StartsAt()) {
		return nil, &StateError{Message: "the event has already started"}
	}
	return s.WithdrawAny(ctx, complex, actor, eventID, registrationID)
}

// WithdrawAny is Withdraw for any event of the complex, a tournament category's
// container included, with no time limit of its own: the tournaments domain
// withdraws its pairs through it and applies its own. A pair in a drawn bracket
// leaves it exactly as a pair withdrawing itself after the draw does (its
// matches become walkovers), and is still refunded.
func (s *Service) WithdrawAny(ctx context.Context, complex *complexstore.Complex, actor Actor, eventID, registrationID uuid.UUID) (*Refund, error) {
	if actor.UserID == nil {
		return nil, ErrNoActor
	}
	ev, err := s.AnyEvent(ctx, complex.ID, eventID)
	if err != nil {
		return nil, err
	}
	reg, err := s.store.GetRegistration(ctx, registrationID)
	if err != nil {
		return nil, err
	}
	if reg.EventID != ev.ID || reg.ComplexID != complex.ID {
		return nil, data.ErrRecordNotFound
	}
	// The refund is marked owed in the cancellation's own write, so the refund
	// sweep finishes it if this request never does.
	res, err := s.store.CancelByOwner(ctx, registrationID)
	if err != nil {
		if errors.Is(err, eventstore.ErrNotCancellable) {
			return nil, &StateError{Message: "the registration has already been cancelled"}
		}
		return nil, err
	}
	s.realtime.PublishBookingChanged(complex.ID)
	s.record(actor, complex.ID, "withdraw", "open_play_registration", res.Registration.ID, res.Registration)

	// The rest runs on its own context: the owner closing the tab must not leave
	// the pair in the bracket or the person unrefunded.
	rctx := context.WithoutCancel(ctx)
	if res.Drawn && s.tournaments != nil {
		// As for a pair leaving by itself: the spot is already ended, so a failure
		// is logged, and the owner can still load the walkovers by hand.
		if err := s.tournaments.PairWithdrawn(rctx, registrationID); err != nil {
			s.logger.Error("tournament withdrawal: the pair's matches were not turned into walkovers", "error", err, "registration_id", registrationID)
		}
	}
	refund := s.refundCancelledRegistration(rctx, complex, ev, registrationID)
	return &refund, nil
}
