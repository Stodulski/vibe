package complexes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/stodulski/vibe-server/internal/audit"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/indexnow"
	"github.com/stodulski/vibe-server/internal/mp"
	"github.com/stodulski/vibe-server/internal/mpcred"
	"github.com/stodulski/vibe-server/internal/platform/sentryx"
	"github.com/stodulski/vibe-server/internal/storage"
)

// The refusals this module raises that are not a plain "not found". Each one
// carries a decision the handler turns into a status and a sentence.
var (
	// ErrSlugTaken reports that the public URL an owner asked for is already
	// serving another venue, or is one of the client's own reserved routes.
	ErrSlugTaken = errors.New("slug is already taken")
	// ErrAlreadyOwnsComplex reports that the account already owns a live
	// complex: one account owns exactly one complex, enforced by the
	// database's partial unique index on complexes.owner_id.
	ErrAlreadyOwnsComplex = errors.New("account already owns a complex")
	// ErrActiveBookings reports that an operation was refused because the venue
	// still has live bookings. Deletion, disconnecting MercadoPago and
	// connecting a different MercadoPago account all raise it; they answer with
	// different sentences because they are different requests. It is the
	// store's sentinel, re-exported, because the two MercadoPago refusals come
	// out of the store's own transaction.
	ErrActiveBookings = complexstore.ErrActiveBookings
	// ErrActiveSeries reports that deleting the venue was refused because a
	// fixed weekly booking (turno fijo) of it has not ended. It comes out of the
	// store's delete transaction, like the MercadoPago refusals above.
	ErrActiveSeries = complexstore.ErrActiveSeries
	// ErrUnpaidHoldsNotReleased reports that disconnecting MercadoPago stopped
	// because a storefront booking still waiting for its payment could not be
	// released: its checkout link may still be paid, and once the credentials
	// are cleared that payment could not be matched to the venue.
	ErrUnpaidHoldsNotReleased = errors.New("unpaid storefront bookings could not be released")
	// ErrUploadsNotConfigured reports that no object storage is wired, so the
	// image endpoints have nothing to sign against.
	ErrUploadsNotConfigured = errors.New("image uploads are not configured")
	// ErrForeignObject reports that a URL names no object of this storage, or
	// names one through a path this service never mints.
	ErrForeignObject = errors.New("url does not belong to this storage")
	// ErrMPConnectWithoutUserID reports that MercadoPago answered the connect
	// exchange without naming the seller account (user_id). Storing it as "0"
	// made every payment the venue took fail the collector check, so the
	// connect is refused and the owner starts it again.
	ErrMPConnectWithoutUserID = errors.New("mercadopago connected no seller account")
)

// Actor is who a change is attributed to, as the handler read it off the
// request. The service needs it for the audit trail and for nothing else.
type Actor struct {
	// UserID is the authenticated owner, or nil for a system action.
	UserID *uuid.UUID
	// IP is the address the request arrived from.
	IP string
}

// Dependencies is everything the service needs from the outside world.
type Dependencies struct {
	Store    Store
	Courts   CourtStore
	Bookings BookingStore
	// Payments exchanges an OAuth code for an owner's own credentials.
	Payments PaymentConnector
	// Attempts holds the MercadoPago OAuth attempts registered before the
	// redirect, so the callback can finish in any browser.
	Attempts OAuthAttemptStore
	// OAuth refreshes those credentials before they expire. It is a separate
	// client from Payments in cmd/api, on its own circuit breaker: a sweep over
	// other people's expired credentials must not be able to take checkout down
	// for every tenant at once.
	OAuth TokenRefresher
	// Locks serializes the refresh of one venue's credentials across instances
	// and across the two paths that refresh them, the cron and checkout.
	Locks   Locker
	Storage storage.ObjectStorage
	Audit   Recorder
	Logger  *slog.Logger
	// Run schedules background work on the application's tracked goroutines, so
	// cleanup started here still completes during a graceful shutdown.
	Run func(func())
	// Pages hears about each committed change to a complex's public page. Nil
	// publishes nothing.
	Pages PageIndexer
	// Notify emails the owner when MercadoPago is connected, disconnected, or
	// stops renewing the connection; RefreshNotices remembers which refusal
	// the owner was told about. Nil Notify sends nothing; nil RefreshNotices
	// sends no refresh-failure notice.
	Notify         MPNotifier
	RefreshNotices MPRefreshNoticeStore
}

// TokenRefresher renews a seller's MercadoPago OAuth credentials.
type TokenRefresher interface {
	RefreshOAuthToken(ctx context.Context, refreshToken string) (*mp.OAuthTokens, error)
}

// Locker is the cross-instance lock the credential refresh takes. It is
// satisfied by data.LockStore; declared here so the module names the one
// operation it needs.
type Locker interface {
	TryAdvisory(ctx context.Context, key string) (acquired bool, release func(), err error)
}

// Service holds this module's rules: what a venue may be called, what a public
// URL may be, when a venue may be deleted or disconnected from MercadoPago, and
// which objects belong to which tenant.
type Service struct {
	// The five venue ports, all satisfied by the one store Dependencies
	// carries. They are separate fields so a rule reads through the port it
	// actually needs: what a call site touches is visible at the call site.
	venues      VenueReader
	venueWrites VenueWriter
	slugs       SlugStore
	schedules   ScheduleStore
	credentials CredentialStore

	courts   CourtStore
	bookings BookingStore
	holds    HoldReleaser
	payments PaymentConnector
	attempts OAuthAttemptStore
	oauth    TokenRefresher
	locks    Locker
	storage  storage.ObjectStorage
	audit    Recorder
	logger   *slog.Logger
	run      func(func())
	pages    PageIndexer
	notify   MPNotifier
	notices  MPRefreshNoticeStore
	cfg      Config

	// refreshLockPoll and refreshLockWait pace and bound the wait for another
	// refresh of the same venue to finish. Fields rather than constants so a
	// test does not have to sit through them.
	refreshLockPoll time.Duration
	refreshLockWait time.Duration
}

// NewService returns a Service backed by the given dependencies.
func NewService(deps Dependencies, cfg Config) *Service {
	return &Service{
		venues:      deps.Store,
		venueWrites: deps.Store,
		slugs:       deps.Store,
		schedules:   deps.Store,
		credentials: deps.Store,

		courts:   deps.Courts,
		bookings: deps.Bookings,
		payments: deps.Payments,
		attempts: deps.Attempts,
		oauth:    deps.OAuth,
		locks:    deps.Locks,
		storage:  deps.Storage,
		audit:    deps.Audit,
		logger:   deps.Logger,
		run:      deps.Run,
		pages:    deps.Pages,
		notify:   deps.Notify,
		notices:  deps.RefreshNotices,
		cfg:      cfg,

		refreshLockPoll: mpRefreshLockPoll,
		refreshLockWait: mpRefreshLockWait,
	}
}

// SetCourts supplies the court port after construction.
//
// It exists because this domain and the court domain read each other — the
// public venue page lists a venue's courts, and every court read needs the
// venue and its opening hours — so one of the two services has to be built
// before the other exists. Courts takes this service at construction; this one
// takes courts here, once, in cmd/api, before the router is built and therefore
// before any request can be served. It is not a setter anything else may call:
// there is no live reconfiguration behind it, and the only method that reads
// the port panics while it is nil rather than answering a venue page with no
// courts on it.
func (s *Service) SetCourts(courts CourtStore) {
	s.courts = courts
}

// SetHoldReleaser supplies the bookings port that releases unpaid storefront
// bookings, after construction and for the same reason as SetCourts: the
// bookings service is built after this one. Like SetCourts it is called once,
// in cmd/api, before any request is served.
func (s *Service) SetHoldReleaser(holds HoldReleaser) {
	s.holds = holds
}

// record writes an audit entry for a change to a complex. Every write in this
// module acts on the complex itself, so the entity type is fixed.
func (s *Service) record(complexID uuid.UUID, actor Actor, action string, entityID *uuid.UUID, oldVal, newVal any) {
	s.audit.Record(audit.Entry{
		UserID:     actor.UserID,
		ComplexID:  &complexID,
		Action:     action,
		EntityType: "complex",
		EntityID:   entityID,
		OldValue:   oldVal,
		NewValue:   newVal,
		IPAddress:  actor.IP,
	})
}

// List returns every venue an account owns.
func (s *Service) List(ctx context.Context, ownerID uuid.UUID) ([]*complexstore.Complex, error) {
	return s.venues.GetByOwner(ctx, ownerID)
}

// CreateInput is a validated request to open a venue. Slug is already
// normalised and checked for shape by the handler.
type CreateInput struct {
	Name     string
	Slug     string
	Address  string
	City     string
	Province string
	Phone    string
	Email    *string
	// Instagram is the bare handle the handler reduced the input to, or nil.
	Instagram         *string
	DepositPercentage int
	CancellationHours int
	Latitude          *float64
	Longitude         *float64
	// Amenities is already deduplicated and checked against the known
	// vocabulary by the handler. Omitted or `[]` both mean none: the handler
	// normalises both to a non-nil empty slice before this reaches the
	// service.
	Amenities []string
}

// Create opens a venue for an account, refusing a slug another venue already
// holds and an account that is already at its cap, and gives the new venue the
// default 08:00-23:00 week.
//
// It is one cohesive write — validate, persist, record, seed schedules — and
// splitting it would relocate sequential steps into helpers without reducing
// what a reader holds at once.
//
//nolint:funlen // see the cohesion note above
func (s *Service) Create(ctx context.Context, ownerID uuid.UUID, actor Actor, in CreateInput) (*complexstore.Complex, error) {
	// Ensure slug uniqueness.
	exists, err := s.slugs.SlugExists(ctx, in.Slug)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrSlugTaken
	}

	// One account owns exactly one complex. This is the fast-path check; the
	// database's partial unique index on complexes.owner_id is the authority
	// (see the ErrDuplicateOwner mapping below), the same split Insert already
	// has between SlugExists and complexes_slug_live_key.
	owned, err := s.venues.GetByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	if len(owned) >= 1 {
		return nil, ErrAlreadyOwnsComplex
	}

	// A new venue lists nothing yet unless the caller named some at creation.
	// Either way this must be an empty list, not nil: the column is NOT NULL
	// and an explicit NULL parameter does not fall back to the column
	// default, so a nil slice failed every creation with a 500.
	amenities := in.Amenities
	if amenities == nil {
		amenities = []string{}
	}

	complex := &complexstore.Complex{
		OwnerID:           ownerID,
		Name:              in.Name,
		Slug:              in.Slug,
		Address:           in.Address,
		City:              in.City,
		Province:          in.Province,
		CountryCode:       "AR",
		Currency:          "ARS",
		Phone:             in.Phone,
		Email:             in.Email,
		Instagram:         in.Instagram,
		DepositPercentage: in.DepositPercentage,
		CancellationHours: in.CancellationHours,
		Latitude:          in.Latitude,
		Longitude:         in.Longitude,
		Amenities:         amenities,
	}

	err = s.venueWrites.Insert(ctx, complex)
	if err != nil {
		// The check above said the slug was free and the constraint disagreed:
		// either another request took it in between, or the two are answering
		// different questions. Either way the owner is told which field to
		// change instead of being handed a 500.
		if errors.Is(err, complexstore.ErrDuplicateSlug) {
			return nil, ErrSlugTaken
		}
		if errors.Is(err, complexstore.ErrDuplicateOwner) {
			return nil, ErrAlreadyOwnsComplex
		}
		return nil, err
	}

	s.record(complex.ID, actor, "create", &complex.ID, nil, complex)
	s.pageChanged(ctx, indexnow.Change{ComplexID: complex.ID, After: publicSnapshot(complex)})

	// Create default schedules (Mon-Sun, 08:00-23:00).
	days := []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}
	for _, day := range days {
		schedule := &complexstore.Schedule{
			ComplexID: complex.ID,
			Day:       day,
			OpenTime:  "08:00",
			CloseTime: "23:00",
			IsClosed:  false,
		}
		if err := s.schedules.UpsertSchedule(ctx, schedule); err != nil {
			return nil, err
		}
	}

	return complex, nil
}

// SlugStatus answers whether a public URL can be claimed, and what to use
// instead when it cannot.
type SlugStatus struct {
	// Slug is the normalised form of what the caller asked about.
	Slug string
	// Valid reports whether the input is a slug at all. An empty or malformed
	// one is not "taken"; the form's own validation says so, and reporting it
	// as unavailable would make the field name the wrong reason.
	Valid bool
	// Available reports whether the slug is free to claim.
	Available bool
	// Suggestion is the first free "slug-N", empty when none is within reach or
	// when the slug is free.
	Suggestion string
}

// SlugAvailable reports whether a public URL is free.
//
// H-13: a reserved slug (see reservedSlugs) is unavailable even though no
// complex has ever claimed it in the database — this is the suggestion path
// too, and it must not tell an owner "admin" is free just because nobody has
// raced them to it. Folding it into the taken set also makes suggestSlug skip
// it for free, the same way it already skips a slug another complex holds.
func (s *Service) SlugAvailable(ctx context.Context, raw string) (SlugStatus, error) {
	slug := slugify(raw)

	if slug == "" || !slugValidRX.MatchString(slug) || len(slug) > maxSlugLength {
		return SlugStatus{Slug: slug, Valid: false, Available: false}, nil
	}

	existing, err := s.slugs.SlugsWithPrefix(ctx, slug)
	if err != nil {
		return SlugStatus{}, err
	}

	taken := make(map[string]bool, len(existing))
	for _, e := range existing {
		taken[e] = true
	}
	taken[slug] = taken[slug] || reservedSlugs[slug]

	status := SlugStatus{Slug: slug, Valid: true, Available: !taken[slug]}
	if taken[slug] {
		status.Suggestion = suggestSlug(slug, taken)
	}
	return status, nil
}

// UpdateInput is a validated partial update. A nil field keeps its current
// value. Slug is already normalised and checked for shape by the handler.
type UpdateInput struct {
	Name        *string
	Slug        *string
	Address     *string
	City        *string
	Province    *string
	Phone       *string
	Email       *string
	LogoURL     *string
	CoverURL    *string
	Description *string
	// Instagram is the bare handle; "" clears it.
	Instagram         *string
	DepositPercentage *int
	CancellationHours *int
	IsActive          *bool
	Latitude          *float64
	Longitude         *float64
	// Amenities is already deduplicated and checked against the known
	// vocabulary by the handler, which is the only layer that can name the
	// offending value in a field error.
	Amenities *[]string
	// ExpectedVersion is the version the client read before it filled in the
	// form, from If-Match or the body. Nil means it sent none, and the write
	// stays the last-write-wins it always was (API-08).
	ExpectedVersion *int
}

// Update applies a partial change to a venue and schedules the cleanup of any
// image it replaced.
//
// Slug uniqueness is checked only when the slug actually changes: comparing a
// venue against itself would report every save of an unrelated field as "slug
// taken".
//
// It is one cohesive write — apply, persist, record, clean up — and splitting
// it would relocate sequential steps into helpers without reducing what a
// reader holds at once.
//
//nolint:funlen // see the cohesion note above
func (s *Service) Update(ctx context.Context, complex *complexstore.Complex, actor Actor, in UpdateInput) (*complexstore.Complex, error) {
	before := publicSnapshot(complex)
	oldLogoURL := complex.LogoURL
	oldCoverURL := complex.CoverURL

	if in.Slug != nil && *in.Slug != complex.Slug {
		taken, err := s.slugs.SlugExists(ctx, *in.Slug)
		if err != nil {
			return nil, err
		}
		if taken {
			return nil, ErrSlugTaken
		}
	}

	if in.Name != nil {
		complex.Name = *in.Name
	}
	if in.Slug != nil {
		complex.Slug = *in.Slug
	}
	if in.Address != nil {
		complex.Address = *in.Address
	}
	if in.City != nil {
		complex.City = *in.City
	}
	if in.Province != nil {
		complex.Province = *in.Province
	}
	if in.Latitude != nil {
		complex.Latitude = in.Latitude
	}
	if in.Amenities != nil {
		complex.Amenities = *in.Amenities
	}
	if in.Longitude != nil {
		complex.Longitude = in.Longitude
	}
	if in.Phone != nil {
		complex.Phone = *in.Phone
	}
	if in.Email != nil {
		complex.Email = in.Email
	}
	if in.LogoURL != nil {
		complex.LogoURL = in.LogoURL
	}
	if in.CoverURL != nil {
		complex.CoverURL = in.CoverURL
	}
	if in.Description != nil {
		// A blank description is no description. The in-memory value must be
		// nil too, or the owner's response would echo "" where the row holds NULL.
		complex.Description = nil
		if *in.Description != "" {
			complex.Description = in.Description
		}
	}
	if in.Instagram != nil {
		// Same rule as the description: blank is none, nil in memory as in the row.
		complex.Instagram = nil
		if *in.Instagram != "" {
			complex.Instagram = in.Instagram
		}
	}
	if in.DepositPercentage != nil {
		complex.DepositPercentage = *in.DepositPercentage
	}
	if in.CancellationHours != nil {
		complex.CancellationHours = *in.CancellationHours
	}
	if in.IsActive != nil {
		complex.IsActive = *in.IsActive
	}

	if err := s.venueWrites.Update(ctx, complex, in.ExpectedVersion); err != nil {
		// A precondition that no longer holds and a row that is gone both come
		// back as zero rows, and the caller has to be told them apart: one is
		// worth retrying against the current version, the other is not. The
		// row is still there iff this read finds it.
		if errors.Is(err, data.ErrRecordNotFound) && in.ExpectedVersion != nil {
			if _, readErr := s.venues.GetByID(ctx, complex.ID); readErr == nil {
				return nil, data.ErrEditConflict
			}
		}
		return nil, err
	}

	s.record(complex.ID, actor, "update", &complex.ID, nil, complex)
	s.pageChanged(ctx, indexnow.Change{ComplexID: complex.ID, Before: before, After: publicSnapshot(complex)})

	// Clean up old images from R2 when URLs change.
	//
	//nolint:contextcheck // intentionally detached, see cleanupReplacedImage.
	s.cleanupReplacedImage(in.LogoURL, oldLogoURL, "logo")
	//nolint:contextcheck // see the identical justification above.
	s.cleanupReplacedImage(in.CoverURL, oldCoverURL, "cover")

	return complex, nil
}

// cleanupReplacedImage deletes the object a changed image URL left behind.
//
// It runs on the application's tracked background goroutines rather than in the
// request: the owner's save is already done, and a storage outage must not fail
// it.
func (s *Service) cleanupReplacedImage(newURL, oldURL *string, kind string) {
	if s.storage == nil || newURL == nil || oldURL == nil || *oldURL == "" || *newURL == *oldURL {
		return
	}

	stale := *oldURL
	s.run(func() {
		if key, ok := s.storage.KeyFromPublicURL(stale); ok {
			if err := s.storage.DeleteObject(context.Background(), key); err != nil {
				s.logger.Error("storage: failed to delete old "+kind, "error", err, "key", key)
			}
		}
	})
}

// Delete closes a venue and everything under it.
//
// This is the one cascading operation in the module: it soft-deletes the
// venue's courts and cancels its future bookings, so it is refused outright
// while any booking is still live.
//
// The venue and its courts go down in one transaction (SoftDeleteCascade, which
// leans on the soft-delete cascade trigger and verifies the result), so there is
// no window in which the venue is deleted and its courts are not. Cancelling
// future bookings stays outside it: those are a separate table with its own
// status machine, a cancellation that fails is recoverable by hand, and the
// guard above has already established there are none live.
func (s *Service) Delete(ctx context.Context, complex *complexstore.Complex, actor Actor) (courtsDeactivated int, err error) {
	hasActive, err := s.bookings.HasActiveBookings(ctx, complex.ID)
	if err != nil {
		return 0, err
	}
	if hasActive {
		return 0, ErrActiveBookings
	}

	courtsDeactivated, err = s.venueWrites.SoftDeleteCascade(ctx, complex.ID)
	if err != nil {
		return 0, err
	}

	s.record(complex.ID, actor, "delete", &complex.ID, complex, deletionOutcome{CourtsDeactivated: courtsDeactivated})
	s.pageChanged(ctx, indexnow.Change{ComplexID: complex.ID, Before: publicSnapshot(complex)})

	if err := s.bookings.CancelFutureByComplex(ctx, complex.ID); err != nil {
		s.logger.Error("failed to cancel future bookings for complex", "error", err, "complex_id", complex.ID)
	}

	return courtsDeactivated, nil
}

// PublicProfile is everything the storefront page of a venue is allowed to
// know.
type PublicProfile struct {
	Complex   PublicComplex
	Courts    []CourtWithPrices
	Schedules []*complexstore.Schedule
}

// GetPublic returns the page a client lands on from a shared link.
//
// A deactivated venue is closed to the public and answers the same
// data.ErrRecordNotFound a venue that does not exist answers. Only the booking
// write used to check this, so a venue that switched itself off kept serving
// its address, phone, courts and prices, and answered every booking attempt
// with a bare 404 the page could not explain.
//
// A slug that no live complex holds but a deleted one did answers with a
// *goneError instead, which the handler turns into 410 Gone.
func (s *Service) GetPublic(ctx context.Context, slug string) (*PublicProfile, error) {
	complex, err := s.venues.GetBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, s.goneFor(ctx, slug, err)
		}
		return nil, err
	}
	if !complex.IsActive {
		return nil, data.ErrRecordNotFound
	}

	courtsWithPrices, err := s.publicCourts(ctx, complex.ID)
	if err != nil {
		return nil, err
	}

	schedules, err := s.schedules.GetSchedules(ctx, complex.ID)
	if err != nil {
		return nil, err
	}

	return &PublicProfile{
		Complex:   newPublicComplex(complex),
		Courts:    courtsWithPrices,
		Schedules: schedules,
	}, nil
}

// goneError is the public page's 410 answer: the slug belonged to a complex
// that was deleted and no live complex holds it now. It carries only the name
// and city the body may name.
type goneError struct {
	venue complexstore.GoneComplex
}

func (e *goneError) Error() string { return "complex is gone" }

// goneFor decides between 410 and the live lookup's own answer for a slug the
// live lookup found nothing for. A read failure stays a failure.
func (s *Service) goneFor(ctx context.Context, slug string, notFound error) error {
	gone, err := s.venues.GetGoneBySlug(ctx, slug)
	switch {
	case err == nil:
		return &goneError{venue: *gone}
	case errors.Is(err, data.ErrRecordNotFound):
		return notFound
	default:
		return err
	}
}

// publicCourts returns the complex's bookable courts with their price bands.
//
// Only active courts, matching the availability grid. This endpoint used to
// return every court the complex has ever had, so a retired court appeared on
// the page with a price list and no slots to book it in.
func (s *Service) publicCourts(ctx context.Context, complexID uuid.UUID) ([]CourtWithPrices, error) {
	if s.courts == nil {
		// Unreachable in a booted application: cmd/api calls SetCourts before
		// the router is built, and nothing can reach this line before that.
		// It panics rather than answering an empty court list, because a public
		// venue page silently missing every court is a defect that looks like a
		// venue with no courts.
		panic("complexes: the court port was never set; call Service.SetCourts before serving")
	}

	courts, err := s.courts.GetByComplex(ctx, complexID)
	if err != nil {
		return nil, err
	}

	active := make([]*courtstore.Court, 0, len(courts))
	for _, c := range courts {
		if c.IsActive {
			active = append(active, c)
		}
	}

	// Batch-fetch all prices in a single query (instead of N queries).
	courtIDs := make([]uuid.UUID, len(active))
	for i, c := range active {
		courtIDs[i] = c.ID
	}
	allPrices, err := s.courts.GetPricesByCourtIDs(ctx, courtIDs)
	if err != nil {
		return nil, err
	}
	pricesByCourtID := make(map[uuid.UUID][]*courtstore.CourtPrice, len(active))
	for _, p := range allPrices {
		pricesByCourtID[p.CourtID] = append(pricesByCourtID[p.CourtID], p)
	}

	out := make([]CourtWithPrices, len(active))
	for i, c := range active {
		out[i] = CourtWithPrices{Court: c, Prices: pricesByCourtID[c.ID]}
	}
	return out, nil
}

// ScheduleInput is one validated day of a venue's week.
type ScheduleInput struct {
	Day       string
	OpenTime  string
	CloseTime string
	IsClosed  bool
}

// UpdateSchedules replaces a venue's weekly opening hours.
func (s *Service) UpdateSchedules(ctx context.Context, complexID uuid.UUID, actor Actor, in []ScheduleInput) ([]*complexstore.Schedule, error) {
	var schedules []*complexstore.Schedule
	for _, day := range in {
		schedule := &complexstore.Schedule{
			ComplexID: complexID,
			Day:       day.Day,
			OpenTime:  day.OpenTime,
			CloseTime: day.CloseTime,
			IsClosed:  day.IsClosed,
		}
		if err := s.schedules.UpsertSchedule(ctx, schedule); err != nil {
			return nil, err
		}
		schedules = append(schedules, schedule)
	}

	s.record(complexID, actor, "update_schedules", &complexID, nil, schedules)

	return schedules, nil
}

// ConnectMercadoPago exchanges the OAuth code for the owner's own MercadoPago
// credentials, so payments settle into their account rather than the platform's.
// It returns the seller's MercadoPago user id.
//
// Three outcomes besides success are the caller's to tell apart:
// mp.ErrOAuthRejected (MercadoPago refused the code: expired, already used, or
// a mismatched redirect_uri or PKCE verifier — the owner starts again),
// mp.ErrOAuthUnavailable (MercadoPago could not be reached or failed), and
// ErrActiveBookings (the code names a different seller account than the one
// connected, and live bookings still depend on the connected one).
//
// state names an attempt registered by RegisterMercadoPagoOAuthAttempt. With
// no codeVerifier, the attempt is spent before the exchange and supplies the
// verifier; it must have been registered by the acting user for this venue,
// and anything else is ErrOAuthAttemptInvalid with no exchange made. With a
// codeVerifier (clients that kept it in the browser), that verifier is used
// and the attempt, if any, is only spent so it cannot be used again. Either
// way, a spent attempt is put back when MercadoPago could not answer
// (mp.ErrOAuthUnavailable), so the owner can retry the same callback.
func (s *Service) ConnectMercadoPago(ctx context.Context, complexID uuid.UUID, actor Actor, code, redirectURI, codeVerifier, state string) (string, error) {
	var spent *spentMPOAuthAttempt
	if state != "" {
		attempt, err := s.spendMPOAuthAttempt(ctx, complexID, actor, state)
		switch {
		case codeVerifier != "":
			if err != nil && !errors.Is(err, ErrOAuthAttemptInvalid) {
				s.logger.Warn("mp connect: could not spend the oauth attempt", "error", err, "complex_id", complexID)
			}
		case err != nil:
			return "", err
		default:
			codeVerifier = attempt.verifier
		}
		spent = attempt
	}

	tokens, err := s.payments.ExchangeOAuthCode(ctx, code, redirectURI, codeVerifier)
	if err != nil {
		// A rejected code is an owner mistake, not a fault of ours: warn, with
		// the detail MercadoPago gave. Everything else is ours to look at.
		if errors.Is(err, mp.ErrOAuthRejected) {
			s.logger.Warn("mp connect: oauth code rejected", "error", err, "complex_id", complexID)
		} else {
			// The cause of the 502 or 500 the handler answers: one event for it.
			s.logger.ErrorContext(sentryx.CausesResponse(ctx), "mp connect: oauth exchange failed", "error", err, "complex_id", complexID)
		}
		if errors.Is(err, mp.ErrOAuthUnavailable) && spent != nil {
			s.restoreMPOAuthAttempt(ctx, complexID, spent)
		}
		return "", fmt.Errorf("failed to connect MercadoPago: %w", err)
	}

	if tokens.UserID <= 0 {
		sentryx.Alert(sentryx.CausesResponse(ctx), s.logger, "mp connect: MercadoPago answered without user_id; nothing was stored",
			"MP OAuth connect answered without user_id, connect refused",
			"complex_id", complexID)
		return "", ErrMPConnectWithoutUserID
	}
	mpUserID := strconv.FormatInt(tokens.UserID, 10)

	err = s.credentials.ConnectMPCredentials(ctx, complexID, tokens.AccessToken, tokens.RefreshToken, mpUserID, tokens.ExpiresIn)
	if err != nil {
		if errors.Is(err, ErrActiveBookings) {
			s.logger.Warn("mp connect: refused to replace the seller account while bookings are active", "complex_id", complexID)
		}
		return "", err
	}

	s.record(complexID, actor, "mp_connect", &complexID, nil, nil)
	s.mpConnected(ctx, complexID)

	return mpUserID, nil
}

// mpOAuthAttemptRecord is what an attempt stores under its state.
type mpOAuthAttemptRecord struct {
	ComplexID    uuid.UUID `json:"complex_id"`
	UserID       uuid.UUID `json:"user_id"`
	CodeVerifier string    `json:"code_verifier"`
}

// mpOAuthAttemptScope is what an attempt is stored under besides its state:
// the venue and the user who started it. Only the same user connecting the
// same venue reaches it.
func mpOAuthAttemptScope(complexID, userID uuid.UUID) string {
	return complexID.String() + ":" + userID.String()
}

// RegisterMercadoPagoOAuthAttempt stores the PKCE verifier of an OAuth attempt
// userID is starting for complexID under its state, for one hour and one use.
// Registering the same state again replaces it; the owner's oldest attempts
// beyond mpOAuthAttemptsPerOwner are dropped.
func (s *Service) RegisterMercadoPagoOAuthAttempt(ctx context.Context, complexID, userID uuid.UUID, state, codeVerifier string) error {
	payload, err := json.Marshal(mpOAuthAttemptRecord{ComplexID: complexID, UserID: userID, CodeVerifier: codeVerifier})
	if err != nil {
		return fmt.Errorf("encoding mercadopago oauth attempt: %w", err)
	}
	return s.attempts.Store(ctx, mpOAuthAttemptScope(complexID, userID), state, payload, mpOAuthAttemptTTL)
}

// spentMPOAuthAttempt is an attempt taken out of the store, with what it takes
// to put it back.
type spentMPOAuthAttempt struct {
	scope, state string
	payload      []byte
	verifier     string
}

// spendMPOAuthAttempt consumes the acting user's attempt under state for this
// venue and returns it. Nobody else's attempt is ever touched: the scope is
// part of the key.
func (s *Service) spendMPOAuthAttempt(ctx context.Context, complexID uuid.UUID, actor Actor, state string) (*spentMPOAuthAttempt, error) {
	if actor.UserID == nil {
		return nil, ErrOAuthAttemptInvalid
	}
	scope := mpOAuthAttemptScope(complexID, *actor.UserID)
	payload, err := s.attempts.Consume(ctx, scope, state)
	if err != nil {
		if errors.Is(err, ErrOAuthAttemptInvalid) {
			s.logger.Warn("mp connect: no oauth attempt for this owner and venue", "complex_id", complexID)
		}
		return nil, err
	}
	var rec mpOAuthAttemptRecord
	if err := json.Unmarshal(payload, &rec); err != nil {
		return nil, fmt.Errorf("decoding mercadopago oauth attempt: %w", err)
	}
	// The scope already says whose it is; the record agreeing is a second check.
	if rec.ComplexID != complexID || rec.UserID != *actor.UserID {
		s.logger.Warn("mp connect: oauth attempt does not belong to this owner or venue", "complex_id", complexID)
		return nil, ErrOAuthAttemptInvalid
	}
	return &spentMPOAuthAttempt{scope: scope, state: state, payload: payload, verifier: rec.CodeVerifier}, nil
}

// restoreMPOAuthAttempt puts a spent attempt back for another full TTL, so a
// callback that failed on MercadoPago's side can be retried. MercadoPago's own
// code expires long before that, which is what really bounds the retry.
func (s *Service) restoreMPOAuthAttempt(ctx context.Context, complexID uuid.UUID, spent *spentMPOAuthAttempt) {
	// The exchange may have failed because the client went away; putting the
	// attempt back must not depend on the request still being alive.
	if err := s.attempts.Store(context.WithoutCancel(ctx), spent.scope, spent.state, spent.payload, mpOAuthAttemptTTL); err != nil {
		s.logger.Warn("mp connect: could not put the oauth attempt back", "error", err, "complex_id", complexID)
	}
}

// DisconnectMercadoPago drops the owner's stored credentials. It is refused
// (ErrActiveBookings) while the venue still has live bookings: those are money
// that still has to be collected or returned through that connection. The
// refusal and the clear are one atomic store operation, so a booking committed
// between a separate check and a separate write cannot slip through.
//
// A storefront booking still waiting for its payment is not one of those: the
// owner never had it (owner decision 2026-11-08). It is released first, its
// checkout link closed and the booking cancelled, because the webhook matches a
// payment to the venue by the seller identity cleared here. If one cannot be
// released the disconnect stops with ErrUnpaidHoldsNotReleased.
//
// The grant is not revoked at MercadoPago: its API documents no endpoint for a
// seller's authorization to be revoked by the application (the docs list
// revocation only as something the seller does, or that follows a password
// change or the application's deletion — see
// https://www.mercadopago.com.ar/developers/en/docs/security/oauth/management),
// and none is invented here. The access and refresh tokens we drop therefore
// stay valid at MercadoPago until they expire or the seller revokes the
// authorization from their own MercadoPago account.
func (s *Service) DisconnectMercadoPago(ctx context.Context, complexID uuid.UUID, actor Actor) error {
	// Refuse before touching anything: releasing a visitor's checkout for a
	// disconnect that is refused anyway would cancel it for nothing. The store's
	// own check below stays the guard of record, inside its transaction.
	owned, err := s.bookings.HasBookingsOtherThanUnpaidHolds(ctx, complexID)
	if err != nil {
		return err
	}
	if owned {
		return ErrActiveBookings
	}
	if err := s.holds.ReleaseUnpaidHolds(ctx, complexID); err != nil {
		return fmt.Errorf("%w: %w", ErrUnpaidHoldsNotReleased, err)
	}
	if err := s.credentials.DisconnectMPCredentials(ctx, complexID); err != nil {
		return err
	}

	s.record(complexID, actor, "mp_disconnect", &complexID, nil, nil)
	s.mpDisconnected(ctx, complexID)
	return nil
}

// PresignedUpload is a short-lived URL the browser uploads straight to, so
// image bytes never pass through this service.
type PresignedUpload struct {
	UploadURL string
	PublicURL string
	Key       string
}

// PresignUpload signs an upload into the calling complex's own namespace.
//
// The validated content type is the one that gets signed, and its extension is
// the one the key carries. Both were once hardcoded to webp while three types
// were accepted, so a client legitimately declaring image/jpeg got a URL that
// only accepts image/webp — the upload either failed at R2 or succeeded by
// lying about itself.
func (s *Service) PresignUpload(ctx context.Context, complexID uuid.UUID, kind, contentType string, fileSize int64) (*PresignedUpload, error) {
	if s.storage == nil {
		return nil, ErrUploadsNotConfigured
	}

	ext := allowedContentTypes[contentType]
	key := fmt.Sprintf("%s%s/%s.%s", uploadKeyPrefix(complexID), kind, uuid.New(), ext)

	uploadURL, publicURL, err := s.storage.GeneratePresignedPUT(ctx, key, contentType, fileSize, 10*time.Minute)
	if err != nil {
		return nil, err
	}

	return &PresignedUpload{UploadURL: uploadURL, PublicURL: publicURL, Key: key}, nil
}

// DeleteUpload removes an image, and only one inside the calling complex's own
// namespace.
//
// The route guard proved the caller owns the complex in the *path*; nothing
// else proves they own the object in the *body*. Every venue's logo_url and
// cover_url are public (the sitemap enumerates the slugs and the public complex
// endpoint hands out both URLs), so without the comparison below one
// authenticated owner could delete every rival venue's images.
//
// H-12: strings.HasPrefix compares raw strings, and a key of
// complexes/{A}/../{B}/logo/x.jpg lexically starts with A's prefix — the
// comparison passed a delete that targets B's object straight through. CPX-04
// reproduced this against production: no cross-tenant object was actually
// removed, but only because the storage SDK normalizes ".." out of the path it
// sends to R2 while the request's signature was computed over the raw key, so
// R2 answered SignatureDoesNotMatch (403) and it surfaced as a
// caller-triggered 500 — an accident of URL normalization stood in for the
// check, not the check itself.
//
// A ".." segment is rejected outright rather than cleaned and allowed:
// PresignUpload only ever builds keys shaped complexes/{id}/{type}/{uuid}.{ext},
// so a legitimate key never contains one. Resolving it with path.Clean and
// letting a passing comparison decide would silently rewrite what the caller
// asked for into a different key entirely, which is not a decision this
// endpoint should make quietly.
//
// A prefix mismatch answers data.ErrRecordNotFound rather than a refusal,
// matching the convention documented in internal/clients: telling the caller
// the object exists but is not theirs turns this endpoint into a probe for
// another tenant's storage keys.
func (s *Service) DeleteUpload(ctx context.Context, complexID uuid.UUID, publicURL string) error {
	if s.storage == nil {
		return ErrUploadsNotConfigured
	}

	key, ok := s.storage.KeyFromPublicURL(publicURL)
	if !ok {
		return ErrForeignObject
	}
	if strings.Contains(key, "..") {
		return ErrForeignObject
	}

	// Normalize before comparing, not after — path.Clean the key (collapsing
	// redundant slashes and "." segments), compare that against the prefix, and
	// delete the cleaned key rather than the raw one.
	cleanKey := path.Clean(key)
	if !strings.HasPrefix(cleanKey, uploadKeyPrefix(complexID)) {
		return data.ErrRecordNotFound
	}

	return s.storage.DeleteObject(ctx, cleanKey)
}

// ---------------------------------------------------------------------------
// Background work
// ---------------------------------------------------------------------------

// mpRefreshResult is what happened to one complex's refresh attempt.
type mpRefreshResult int

const (
	mpRefreshOK mpRefreshResult = iota
	mpRefreshFailed
	// mpRefreshSkipped means there was nothing to refresh — the credential read
	// as not-connected, which ListComplexesNeedingMPRefresh's own filter should
	// already have excluded. Defensive, not expected.
	mpRefreshSkipped
)

// RefreshMPTokens proactively refreshes the OAuth tokens of every connected
// venue. MercadoPago tokens expire after ~6 months; the caller's 12h cadence
// keeps them fresh.
//
// It is called by cmd/api's scheduler rather than by a route, and it is here
// rather than there because it is the same credential lifecycle
// ConnectMercadoPago opens and DisconnectMercadoPago closes.
func (s *Service) RefreshMPTokens(ctx context.Context) {
	// Narrowed to complexes whose token has no known expiry or expires within
	// 30 days, instead of GetWithMPConnected's every-connected-complex: MP
	// tokens live ~180 days, and refreshing all of them on every 12h tick was
	// pure waste once the expiry was actually tracked (mp_token_expires_at).
	complexes, err := s.credentials.ListComplexesNeedingMPRefresh(ctx)
	if err != nil {
		sentryx.Alert(ctx, s.logger, "cron_refresh_mp_tokens: failed to get complexes",
			"MP OAuth refresh sweep CRITICAL: cannot fetch complexes",
			"error", err)
		return
	}

	refreshed := 0
	failed := 0
	for _, c := range complexes {
		switch s.refreshOneMPToken(ctx, c) {
		case mpRefreshOK:
			refreshed++
		case mpRefreshFailed:
			failed++
		case mpRefreshSkipped:
			// Not connected (ErrMPNotConnected): ListComplexesNeedingMPRefresh
			// already filters on mp_refresh_token IS NOT NULL, so this is
			// defensive rather than expected — neither a success nor a failure
			// of this run.
		}
	}

	if failed > 0 {
		sentryx.Alert(ctx, s.logger, "cron_refresh_mp_tokens: some complexes failed to refresh",
			"MP OAuth refresh sweep had failures",
			"failed", failed, "total", len(complexes))
	}

	s.logger.Info("cron_refresh_mp_tokens: completed",
		"total", len(complexes),
		"refreshed", refreshed,
		"failed", failed,
	)
}

// refreshOneMPToken refreshes a single complex's MercadoPago OAuth token
// through the same serialized routine checkout uses, and classifies the outcome
// for the sweep's counters. Every failure branch alerts Sentry itself, so the
// caller only has to count.
func (s *Service) refreshOneMPToken(ctx context.Context, c *complexstore.Complex) mpRefreshResult {
	// The access token this sweep saw. When it cannot be read there is nothing
	// to compare against, and the refresh runs unconditionally.
	staleAccess, accessErr := c.SellerAccessToken()
	if accessErr != nil {
		staleAccess = ""
	}

	_, err := s.RefreshMPCredentials(ctx, c.ID, staleAccess)
	switch {
	case err == nil:
		s.logger.Info("cron_refresh_mp_tokens: refreshed token", "complex_id", c.ID, "complex_name", c.Name)
		return mpRefreshOK
	case errors.Is(err, mpcred.ErrMPRefreshNotPersisted):
		// RefreshMPCredentials already logged and alerted.
		return mpRefreshFailed
	case errors.Is(err, mpcred.ErrMPCredentialUnreadable):
		sentryx.Alert(ctx, s.logger, "cron_refresh_mp_tokens: the stored refresh token cannot be decrypted, skipping",
			"MP refresh token UNREADABLE (skipping refresh)",
			"error", err, "complex_id", c.ID, "complex_name", c.Name)
		return mpRefreshFailed
	case errors.Is(err, mpcred.ErrMPNotConnected):
		return mpRefreshSkipped
	case IsMPRefreshRejected(err):
		// A 4xx here is ordinarily MercadoPago answering invalid_grant — the
		// seller revoked access, or the refresh token itself expired — which is
		// an expected, unactionable-by-retry outcome, not an operational
		// failure of this job. Anything else (5xx, network, decode) is.
		// Expected and not fixable by us (the seller revoked the grant): a
		// warning, no per-venue event. It still counts as failed, so the run
		// summary below names it.
		s.logger.Warn("cron_refresh_mp_tokens: MercadoPago rejected the refresh token",
			"error", err, "complex_id", c.ID, "complex_name", c.Name)
	default:
		sentryx.Alert(ctx, s.logger, "cron_refresh_mp_tokens: failed to refresh token",
			"MP OAuth refresh FAILED",
			"error", err, "complex_id", c.ID, "complex_name", c.Name)
	}
	return mpRefreshFailed
}

// IsMPRefreshRejected reports whether a RefreshMPCredentials failure was
// MercadoPago's 4xx invalid_grant-style answer — the seller revoked the grant,
// or the refresh token itself expired — rather than an outage (5xx, network,
// decode failure) worth an Error-level page. A rejection is final: retrying
// with the same refresh token cannot succeed, only reconnecting can.
func IsMPRefreshRejected(err error) bool {
	var apiErr *mp.APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode >= 400 && apiErr.StatusCode < 500
}

// ---------------------------------------------------------------------------
// Cross-domain reads
//
// These proxy the store with its exact signature. They exist so another
// domain's entry point into complexes is this service rather than the complex
// store, which is what lets a rule added later (authorization, caching) land in
// one place.
// ---------------------------------------------------------------------------

// GetByID returns one venue. Exported for bookings and payments.
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*complexstore.Complex, error) {
	return s.venues.GetByID(ctx, id)
}

// GetBySlug returns the venue serving a public URL. Exported for courts and
// publicsite.
func (s *Service) GetBySlug(ctx context.Context, slug string) (*complexstore.Complex, error) {
	return s.venues.GetBySlug(ctx, slug)
}

// GetSchedules returns a venue's opening hours. Exported for courts, reporting
// and publicsite.
func (s *Service) GetSchedules(ctx context.Context, complexID uuid.UUID) ([]*complexstore.Schedule, error) {
	return s.schedules.GetSchedules(ctx, complexID)
}

// GetByOwner returns the venues an account owns. Exported for auth, which
// refuses to delete an account that still owns one.
func (s *Service) GetByOwner(ctx context.Context, ownerID uuid.UUID) ([]*complexstore.Complex, error) {
	return s.venues.GetByOwner(ctx, ownerID)
}

// GetAllSlugs returns every public URL the product serves. Exported for
// publicsite's sitemap.
func (s *Service) GetAllSlugs(ctx context.Context) ([]complexstore.ComplexSlug, error) {
	return s.venues.GetAllSlugs(ctx)
}

// ListActiveComplexesForHubs returns every live, switched-on complex with the
// sports of its courts, for publicsite's city hubs and the sitemap's hub entries.
func (s *Service) ListActiveComplexesForHubs(ctx context.Context) ([]complexstore.HubComplex, error) {
	return s.venues.ListActiveComplexesForHubs(ctx)
}

// ListComplexCitiesForHubs returns the city and province of every complex ever
// recorded, switched off or soft-deleted included, so publicsite can keep a city's
// hub after its last switched-on complex goes.
func (s *Service) ListComplexCitiesForHubs(ctx context.Context) ([]complexstore.HubCity, error) {
	return s.venues.ListComplexCitiesForHubs(ctx)
}
