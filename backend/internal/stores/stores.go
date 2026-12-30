package stores

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	auditstore "github.com/stodulski/vibe-server/internal/audit/store"
	authstore "github.com/stodulski/vibe-server/internal/auth/store"
	bookingstore "github.com/stodulski/vibe-server/internal/bookings/store"
	booklinkstore "github.com/stodulski/vibe-server/internal/booklink/store"
	"github.com/stodulski/vibe-server/internal/campaign"
	campaignstore "github.com/stodulski/vibe-server/internal/campaign/store"
	cashboxstore "github.com/stodulski/vibe-server/internal/cashbox/store"
	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	"github.com/stodulski/vibe-server/internal/crypto"
	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/db"
	eventstore "github.com/stodulski/vibe-server/internal/events/store"
	"github.com/stodulski/vibe-server/internal/jobs"
	leadsstore "github.com/stodulski/vibe-server/internal/leads/store"
	"github.com/stodulski/vibe-server/internal/lifecycle"
	lifecyclestore "github.com/stodulski/vibe-server/internal/lifecycle/store"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
	productstore "github.com/stodulski/vibe-server/internal/products/store"
	reportstore "github.com/stodulski/vibe-server/internal/reporting/store"
	salestore "github.com/stodulski/vibe-server/internal/sales/store"
	tournamentstore "github.com/stodulski/vibe-server/internal/tournaments/store"
	waitliststore "github.com/stodulski/vibe-server/internal/waitlist/store"
)

// ---------------------------------------------------------------------------
// UserStore — segregated by responsibility
// ---------------------------------------------------------------------------

// UserCRUD defines create, read, update and delete operations for user accounts.
type UserCRUD interface {
	Insert(ctx context.Context, user *authstore.User) error
	GetByEmail(ctx context.Context, email string) (*authstore.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*authstore.User, error)
	Update(ctx context.Context, user *authstore.User) error
	UpdatePassword(ctx context.Context, userID uuid.UUID, newHash []byte) error
	Delete(ctx context.Context, userID uuid.UUID) error
}

// UserVerificationManager manages email verification and onboarding state for a user.
type UserVerificationManager interface {
	SetEmailVerified(ctx context.Context, userID uuid.UUID) error
	DeleteUnverifiedStale(ctx context.Context) error
}

// UserSecurityManager tracks failed login attempts used for account lockout.
type UserSecurityManager interface {
	IncrementFailedAttempts(ctx context.Context, userID uuid.UUID) error
	ResetFailedAttempts(ctx context.Context, userID uuid.UUID) error
}

// UserStore composes every user-related store capability.
type UserStore interface {
	UserCRUD
	UserVerificationManager
	UserSecurityManager
}

// ---------------------------------------------------------------------------
// UserIdentityStore — external identity links (Sign in with Google)
// ---------------------------------------------------------------------------

// UserIdentityStore links and looks up the external identities linked to a
// local account. Not tenant-scoped, like UserStore: an identity link belongs
// to the platform account, not to any one complex.
type UserIdentityStore interface {
	Insert(ctx context.Context, identity *authstore.UserIdentity) error
	GetByProviderSubject(ctx context.Context, provider, subject string) (*authstore.UserIdentity, error)
	GetByUser(ctx context.Context, userID uuid.UUID) ([]*authstore.UserIdentity, error)
}

// ---------------------------------------------------------------------------
// EmailVerificationStore — already well-sized
// ---------------------------------------------------------------------------

// EmailVerificationStore manages email verification tokens.
type EmailVerificationStore interface {
	Insert(ctx context.Context, userID uuid.UUID, tokenHash []byte) error
	InsertWithCooldown(ctx context.Context, userID uuid.UUID, tokenHash []byte) error
	GetByHash(ctx context.Context, tokenHash []byte) (*authstore.EmailVerificationToken, error)
	DeleteByUser(ctx context.Context, userID uuid.UUID) (int64, error)
	DeleteExpired(ctx context.Context) error
}

// ---------------------------------------------------------------------------
// PasswordResetStore — already well-sized
// ---------------------------------------------------------------------------

// PasswordResetStore manages password reset tokens.
type PasswordResetStore interface {
	InsertWithCooldown(ctx context.Context, userID uuid.UUID, tokenHash []byte) error
	GetByHash(ctx context.Context, tokenHash []byte) (*authstore.PasswordResetToken, error)
	DeleteByUser(ctx context.Context, userID uuid.UUID) error
	DeleteExpired(ctx context.Context) error
}

// ---------------------------------------------------------------------------
// EmailChangeStore — already well-sized
// ---------------------------------------------------------------------------

// EmailChangeStore manages pending email-change requests: at most one per
// account, created by PUT /auth/me and consumed by POST
// /auth/confirm-email-change.
type EmailChangeStore interface {
	Put(ctx context.Context, userID uuid.UUID, newEmail string, tokenHash []byte) error
	Peek(ctx context.Context, tokenHash []byte) (*authstore.EmailChangeRequest, error)
	Consume(ctx context.Context, tokenHash []byte) error
	GetPendingByUser(ctx context.Context, userID uuid.UUID) (*authstore.EmailChangeRequest, error)
	DeleteExpired(ctx context.Context) error
}

// ---------------------------------------------------------------------------
// BookingLinkTokenStore — a credential's lifecycle, not a booking's
// ---------------------------------------------------------------------------

// BookingLinkTokenStore mints and resolves the single-purpose access tokens
// that authorize a booking's public routes (specs/booking-link-credential).
//
// A top-level Stores field, matching EmailVerificationStore/PasswordResetStore
// rather than composed into BookingStore (ISP): these three methods are a
// credential's lifecycle, not a booking's.
type BookingLinkTokenStore interface {
	Mint(ctx context.Context, bookingID uuid.UUID, expiresAt time.Time) (plaintext string, err error)
	// ResolveBooking returns the enriched booking and the token's stored
	// expiry in one JOIN, mirroring GetByID's hand-written SELECT.
	// ErrRecordNotFound means no row carries that hash — never that the row
	// expired; the caller decides expiry.
	ResolveBooking(ctx context.Context, plaintext string) (*bookingstore.Booking, time.Time, error)
	DeleteExpiredTerminal(ctx context.Context, retention time.Duration) error
}

// ---------------------------------------------------------------------------
// TokenStore — segregated into reader/writer
// ---------------------------------------------------------------------------

// TokenReader looks up refresh tokens by their hash.
type TokenReader interface {
	GetRefreshToken(ctx context.Context, tokenHash []byte) (*authstore.RefreshToken, error)
	GetUsedRefreshToken(ctx context.Context, tokenHash []byte) (*authstore.RefreshToken, error)
}

// TokenWriter creates, consumes and expires refresh tokens.
type TokenWriter interface {
	InsertRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash []byte, ttl time.Duration) error
	MarkRefreshTokenUsed(ctx context.Context, tokenHash []byte) error
	DeleteRefreshToken(ctx context.Context, tokenHash []byte) error
	DeleteAllForUser(ctx context.Context, userID uuid.UUID) error
	DeleteExpired(ctx context.Context) error
}

// TokenStore composes refresh-token read and write access.
type TokenStore interface {
	TokenReader
	TokenWriter
}

// ---------------------------------------------------------------------------
// ComplexStore — segregated by responsibility
// ---------------------------------------------------------------------------

// ComplexCRUD defines create, read, update and soft-delete operations for padel complexes.
type ComplexCRUD interface {
	Insert(ctx context.Context, complex *complexstore.Complex) error
	GetByID(ctx context.Context, id uuid.UUID) (*complexstore.Complex, error)
	GetBySlug(ctx context.Context, slug string) (*complexstore.Complex, error)
	// GetGoneBySlug names the deleted complex that last held a slug no live
	// complex holds, for the public page's 410 answer.
	GetGoneBySlug(ctx context.Context, slug string) (*complexstore.GoneComplex, error)
	GetByOwner(ctx context.Context, ownerID uuid.UUID) ([]*complexstore.Complex, error)
	Update(ctx context.Context, complex *complexstore.Complex, expectedVersion *int) error
	// SoftDeleteCascade soft-deletes the complex and returns how many of its
	// courts went down with it. There is no plain SoftDelete: stamping a
	// complex without closing its courts is the state the soft-delete cascade exists to
	// make unreachable, so the store does not offer a way to ask for it.
	SoftDeleteCascade(ctx context.Context, id uuid.UUID) (int, error)
	SlugExists(ctx context.Context, slug string) (bool, error)
	SlugsWithPrefix(ctx context.Context, base string) ([]string, error)
	GetAllSlugs(ctx context.Context) ([]complexstore.ComplexSlug, error)
	// ListActiveComplexesForHubs feeds the public city hubs and the sitemap's hub
	// entries; it reads active complexes connected to MercadoPago only.
	ListActiveComplexesForHubs(ctx context.Context) ([]complexstore.HubComplex, error)
	// ListComplexCitiesForHubs feeds the city hub page of a city whose complexes
	// are all switched off or deleted; it reads every complex's city and province.
	ListComplexCitiesForHubs(ctx context.Context) ([]complexstore.HubCity, error)
}

// ComplexScheduleManager manages a complex's weekly opening schedule.
type ComplexScheduleManager interface {
	UpsertSchedule(ctx context.Context, schedule *complexstore.Schedule) error
	GetSchedules(ctx context.Context, complexID uuid.UUID) ([]*complexstore.Schedule, error)
}

// ComplexMPManager manages a complex's MercadoPago OAuth credentials.
type ComplexMPManager interface {
	UpdateMPCredentials(ctx context.Context, complexID uuid.UUID, accessToken, refreshToken, userID string, expiresIn int) error
	// ConnectMPCredentials stores freshly authorized credentials, refusing with
	// complexstore.ErrActiveBookings when they name a different seller account
	// than the connected one while bookings are live. The refresh paths keep
	// UpdateMPCredentials: they renew the same account's tokens.
	ConnectMPCredentials(ctx context.Context, complexID uuid.UUID, accessToken, refreshToken, userID string, expiresIn int) error
	// DisconnectMPCredentials clears the connection, refusing with
	// complexstore.ErrActiveBookings while bookings are live; the check and the
	// clear are one transaction.
	DisconnectMPCredentials(ctx context.Context, complexID uuid.UUID) error
	// RecordMPConnectionEnd records when the connection stops working, after
	// MercadoPago refused to renew it, unless the complex changed since version
	// was read. It reports whether this call wrote it.
	RecordMPConnectionEnd(ctx context.Context, complexID uuid.UUID, version int, endsAt time.Time) (bool, error)
	GetWithMPConnected(ctx context.Context) ([]*complexstore.Complex, error)
	// ListComplexesNeedingMPRefresh narrows GetWithMPConnected to complexes
	// whose token has no known expiry or expires within 30 days — what
	// cronRefreshMPTokens actually needs to refresh.
	ListComplexesNeedingMPRefresh(ctx context.Context) ([]*complexstore.Complex, error)
}

// RegistrationLeadStore keeps the people who left a registration form before
// finishing it, and the daily cleanup that keeps that list to thirty days.
type RegistrationLeadStore interface {
	Upsert(ctx context.Context, email, firstName, lastName, phone string) error
	DeleteOlderThan30Days(ctx context.Context) (int64, error)
}

// LifecycleStore is the state the owner lifecycle emails read and write: the
// suppression list, the nudge claims for owners and leads, the owner
// activity stamp and the weekly summary candidates. Each part is the small
// interface its consumer declares.
type LifecycleStore interface {
	lifecycle.OwnerNudgeStore
	lifecycle.LeadNudgeStore
	lifecycle.SuppressionStore
	lifecycle.ActivityStore
	lifecycle.WeeklySummaryStore
}

// WaitlistStore holds the days players asked to hear about when a slot frees
// up: the public join, the claim that notifies them once, and the daily cleanup.
type WaitlistStore interface {
	Insert(ctx context.Context, complexID uuid.UUID, day time.Time, email string) error
	ClaimUnnotified(ctx context.Context, complexID uuid.UUID, day time.Time) ([]waitliststore.Claimed, error)
	DeleteBefore(ctx context.Context, today time.Time) (int64, error)
}

// PlaceWaitlistStore holds the places (an event spot, a tournament category
// spot, a court slot) players asked to hear about when one frees up: the public
// join, the every-minute sweep that claims and notifies them once, and the daily
// cleanup. waitlist.PlaceStore is the consumer's declaration of the same set.
type PlaceWaitlistStore interface {
	WaitlistableEvent(ctx context.Context, complexID, eventID uuid.UUID, now time.Time) (int, error)
	WaitlistableCategoryEvent(ctx context.Context, complexID, categoryID uuid.UUID, now time.Time) (uuid.UUID, int, error)
	WaitlistableCourt(ctx context.Context, complexID, courtID uuid.UUID) error
	CountWaiting(ctx context.Context, complexID uuid.UUID, email string) (int, error)
	InsertEvent(ctx context.Context, complexID, eventID uuid.UUID, email string) error
	InsertSlot(ctx context.Context, e waitliststore.NewSlotEntry) error
	ClaimFreedEvents(ctx context.Context, now time.Time, limit int) ([]waitliststore.FreedEventEntry, error)
	ListWaitingGrids(ctx context.Context, fromDay time.Time, after *waitliststore.SlotGrid, limit int) ([]waitliststore.SlotGrid, error)
	ClaimFreeSlots(ctx context.Context, grid waitliststore.SlotGrid, positions []string) ([]waitliststore.FreedSlotEntry, error)
	RearmTakenSlots(ctx context.Context, grid waitliststore.SlotGrid, positions []string) (int64, error)
	RearmFullEvents(ctx context.Context, now time.Time) (int64, error)
	DeletePast(ctx context.Context, today time.Time) (int64, error)
}

// InstagramConnectionStore keeps each complex's Instagram connection. The
// token is sealed with the credential keyring inside the store.
// complexes.InstagramStore is the consumer's declaration of the same set.
type InstagramConnectionStore interface {
	SaveInstagramConnection(ctx context.Context, c *complexstore.InstagramConnection) error
	GetInstagramConnection(ctx context.Context, complexID uuid.UUID) (*complexstore.InstagramConnection, error)
	DeleteInstagramConnection(ctx context.Context, complexID uuid.UUID) (bool, error)
	ListInstagramTokensDueForRefresh(ctx context.Context, now, refreshBefore, refreshedBefore time.Time, limit int) ([]complexstore.DueInstagramToken, []uuid.UUID, error)
	UpdateInstagramToken(ctx context.Context, complexID uuid.UUID, oldExpiresAt time.Time, token, appScopedUserID string, expiresAt, refreshedAt time.Time) (bool, error)
	MarkExpiredInstagramConnections(ctx context.Context, now time.Time) (int64, error)
	MarkInstagramNeedsReconnect(ctx context.Context, complexID uuid.UUID, oldExpiresAt time.Time) (bool, error)
	InstagramComplexOwner(ctx context.Context, complexID uuid.UUID) (uuid.UUID, error)
	DeleteInstagramConnectionsOfUser(ctx context.Context, metaUserID string, connectedBefore time.Time) ([]uuid.UUID, error)
}

// InstagramStorySettingsStore keeps what each owner chose for the stories
// Vibe publishes on the complex's Instagram account, and lists the latest.
type InstagramStorySettingsStore interface {
	GetStorySettings(ctx context.Context, complexID uuid.UUID) (complexstore.StorySettings, error)
	SaveStorySettings(ctx context.Context, complexID uuid.UUID, in complexstore.StorySettings, dailyStartsOn time.Time) (complexstore.StorySettings, error)
	ListRecentStories(ctx context.Context, complexID uuid.UUID, limit int) ([]complexstore.RecentStory, error)
}

// InstagramStoryQueue is the queue of stories to publish and the account each
// is published with (token opened inside the store).
type InstagramStoryQueue interface {
	QueueFreedStory(ctx context.Context, story complexstore.NewStory) (bool, error)
	QueueStory(ctx context.Context, story complexstore.NewStory) (bool, error)
	ListDailyStoriesDue(ctx context.Context, now, today time.Time, nowHHMM, dedupKey string, limit int) ([]complexstore.DailyStoryDue, error)
	ClaimDueStories(ctx context.Context, now, lockedUntil time.Time, limit int) ([]complexstore.QueuedStory, error)
	SaveStoryState(ctx context.Context, id uuid.UUID, st complexstore.StoryState) error
	SaveStoryContainer(ctx context.Context, id uuid.UUID, containerID string, createdAt time.Time) error
	StoryAccount(ctx context.Context, complexID uuid.UUID) (*complexstore.StoryAccount, error)
	MarkStoryAccountNeedsReconnect(ctx context.Context, complexID uuid.UUID, oldExpiresAt time.Time) error
}

// InstagramStoryStore composes the story settings and the story queue.
// complexes.InstagramStoryStore is the consumer's declaration of the same set.
type InstagramStoryStore interface {
	InstagramStorySettingsStore
	InstagramStoryQueue
}

// ComplexMPRefreshNoticeManager remembers which MercadoPago refresh-failure
// episode each complex's owner was emailed about (complexes.MPRefreshNoticeStore).
type ComplexMPRefreshNoticeManager interface {
	MPRefreshFailureNotified(ctx context.Context, complexID uuid.UUID, episode string) (bool, error)
	RecordMPRefreshFailureNotice(ctx context.Context, complexID uuid.UUID, episode string) error
}

// ComplexConnectionNoticeReader is what the owner's connection notices read:
// who a complex's notice goes to, and which Instagram connections ran out
// unflagged (complexes.InstagramNoticeStore).
type ComplexConnectionNoticeReader interface {
	ComplexOwnerAndName(ctx context.Context, complexID uuid.UUID) (uuid.UUID, string, error)
	ListUnflaggedExpiredInstagramConnections(ctx context.Context, now time.Time, limit int) ([]complexstore.ExpiredInstagramConnection, error)
}

// ComplexStore composes every complex-related store capability.
type ComplexStore interface {
	ComplexCRUD
	ComplexScheduleManager
	ComplexMPManager
	ComplexMPRefreshNoticeManager
	ComplexConnectionNoticeReader
}

// ---------------------------------------------------------------------------
// CourtStore — segregated by responsibility
// ---------------------------------------------------------------------------

// CourtCRUD defines create, read, update and soft-delete operations for courts.
type CourtCRUD interface {
	Insert(ctx context.Context, court *courtstore.Court) error
	GetByID(ctx context.Context, id uuid.UUID) (*courtstore.Court, error)
	GetByComplex(ctx context.Context, complexID uuid.UUID) ([]*courtstore.Court, error)
	Update(ctx context.Context, court *courtstore.Court, expectedVersion *int) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

// CourtPricingManager manages per-court, time-based price rules.
type CourtPricingManager interface {
	InsertPrice(ctx context.Context, price *courtstore.CourtPrice) error
	GetPrices(ctx context.Context, courtID uuid.UUID) ([]*courtstore.CourtPrice, error)
	UpdatePrice(ctx context.Context, price *courtstore.CourtPrice) error
	DeletePrice(ctx context.Context, id uuid.UUID) error
	DeletePricesByCourtID(ctx context.Context, courtID uuid.UUID) error
	GetPricesByCourtIDs(ctx context.Context, courtIDs []uuid.UUID) ([]*courtstore.CourtPrice, error)
	// ReplacePrices atomically replaces a court's whole price table — see its
	// comment in courts.go (H-07). Declared here, alongside the two calls it
	// replaces in internal/courts.Handler.UpdatePrices, because this interface
	// is what cmd/api's own store wiring is built against
	// (courts.NewHandler(d.models.Courts, ...) in cmd/api/app.go): a mock
	// implementing CourtStore there needs an additive stub for this method to
	// keep compiling, and cmd/api/mock_stores_test.go carries one.
	ReplacePrices(ctx context.Context, courtID uuid.UUID, prices []*courtstore.CourtPrice,
		expectedVersion *int) (failedIndex int, err error)
}

// CourtBlockedSlotManager manages manually blocked (unbookable) court slots.
type CourtBlockedSlotManager interface {
	InsertBlockedSlot(ctx context.Context, slot *courtstore.BlockedSlot) error
	GetBlockedSlots(ctx context.Context, courtID uuid.UUID, date time.Time) ([]*courtstore.BlockedSlot, error)
	GetBlockedSlotByID(ctx context.Context, id uuid.UUID) (*courtstore.BlockedSlot, error)
	GetBlockedSlotsByComplex(ctx context.Context, complexID uuid.UUID, dateFrom, dateTo time.Time) ([]*courtstore.BlockedSlot, error)
	GetBlockedSlotsByCourtIDs(ctx context.Context, courtIDs []uuid.UUID, date time.Time) ([]*courtstore.BlockedSlot, error)
	DeleteBlockedSlot(ctx context.Context, id uuid.UUID) error
}

// CourtStore composes every court-related store capability.
type CourtStore interface {
	CourtCRUD
	CourtPricingManager
	CourtBlockedSlotManager
}

// ---------------------------------------------------------------------------
// BookingStore — segregated by responsibility
// ---------------------------------------------------------------------------

// BookingSeriesStore persists fixed weekly bookings (turnos fijos): the series
// rule, the ledger of its settled dates, and the bookings it produced.
type BookingSeriesStore interface {
	// InsertSeries writes the series and its starting exceptions in one
	// transaction, refusing with ErrSlotUnavailable when a booking now covers a
	// date it holds.
	InsertSeries(ctx context.Context, s *bookingstore.Series, exceptions []bookingstore.SeriesException) error
	// InsertSeriesWithBookings is InsertSeries that also books, in the same
	// transaction and linked to the new series, the dates the owner moved to
	// other courts. Those dates are settled in the ledger as booked.
	InsertSeriesWithBookings(ctx context.Context, s *bookingstore.Series, exceptions []bookingstore.SeriesException, moved []*bookingstore.Booking) error
	GetSeries(ctx context.Context, id uuid.UUID) (*bookingstore.Series, error)
	// EndExpiredSeries marks ended the active series whose last day is before day.
	EndExpiredSeries(ctx context.Context, day time.Time) (int64, error)
	EndSeries(ctx context.Context, id uuid.UUID, endsOn *time.Time, status string) (*bookingstore.Series, error)
	// EndSeriesCancelling moves a series' end and cancels the named unpaid,
	// not-yet-started occurrences in one transaction.
	EndSeriesCancelling(ctx context.Context, complexID, seriesID uuid.UUID, cancel []uuid.UUID, note string, now time.Time,
		endsOn *time.Time, status string) (*bookingstore.SeriesEnd, error)
	SeriesDates(ctx context.Context, seriesID uuid.UUID, from, to time.Time) ([]bookingstore.SeriesDate, error)
	// RecordSeriesException settles a date as an exception; false when the date
	// was already settled.
	RecordSeriesException(ctx context.Context, s *bookingstore.Series, date time.Time, reason string) (bool, error)
	SeriesBookingsFrom(ctx context.Context, seriesID uuid.UUID, from time.Time) ([]*bookingstore.Booking, error)
}

// BookingCreator creates new bookings, with a race-safe variant for concurrent slot claims.
type BookingCreator interface {
	Insert(ctx context.Context, booking *bookingstore.Booking) error
	InsertSafe(ctx context.Context, booking *bookingstore.Booking) error
	// InsertSafeWithPayment is InsertSafe plus the counter payment taken for the
	// booking, written in the same transaction. A nil payment is a plain InsertSafe.
	InsertSafeWithPayment(ctx context.Context, booking *bookingstore.Booking, payment *bookingstore.CounterPayment) error
}

// BookingReader queries bookings and the slots they occupy.
type BookingReader interface {
	GetByID(ctx context.Context, id uuid.UUID) (*bookingstore.Booking, error)
	GetByComplex(ctx context.Context, complexID uuid.UUID, dateFrom, dateTo time.Time, filters data.Filters) ([]*bookingstore.Booking, data.Metadata, error)
	GetBookedSlotsByCourtIDs(ctx context.Context, courtIDs []uuid.UUID, date time.Time) ([]bookingstore.BookedSpan, error)
	// BookedSpansBetween is GetBookedSlotsByCourtIDs over a range of days.
	BookedSpansBetween(ctx context.Context, courtIDs []uuid.UUID, from, to time.Time) ([]bookingstore.BookedSpan, error)
	// SeriesOccurrences returns the dates fixed weekly series are holding that
	// no booking covers yet: the one reading every availability decision,
	// the owner's calendar and the materialization job share.
	SeriesOccurrences(ctx context.Context, complexID *uuid.UUID, courtIDs []uuid.UUID, from, to time.Time) ([]bookingstore.SeriesOccurrence, error)
	// EventOccupancies returns the hours active open-play events hold on their
	// courts: read beside SeriesOccurrences by every availability decision.
	EventOccupancies(ctx context.Context, complexID *uuid.UUID, courtIDs []uuid.UUID, from, to time.Time) ([]bookingstore.EventOccupancy, error)
	GetByClient(ctx context.Context, complexID, clientID uuid.UUID, limit int) ([]*bookingstore.Booking, error)
}

// BookingUpdater persists changes to an existing booking.
type BookingUpdater interface {
	Update(ctx context.Context, booking *bookingstore.Booking) error
	// UpdateIfUnchanged writes only while the row still carries the updated_at
	// the caller read; a row that moved answers data.ErrEditConflict.
	UpdateIfUnchanged(ctx context.Context, booking *bookingstore.Booking) error
	// MarkManualBalanceOwed moves refund_status from 'none' to 'partial' and
	// writes no other column.
	MarkManualBalanceOwed(ctx context.Context, booking *bookingstore.Booking) error
	// MarkAttended sets status 'completed' and attended_at on a finished
	// booking nobody marked yet, and reports whether this call wrote it.
	MarkAttended(ctx context.Context, complexID, bookingID uuid.UUID) (bool, error)
}

// BookingStatsQuerier computes dashboard and reporting aggregates over bookings.
type BookingStatsQuerier interface {
	GetDashboardStats(ctx context.Context, complexID uuid.UUID, today time.Time) (*bookingstore.DashboardStats, error)
	GetUpcomingToday(ctx context.Context, complexID uuid.UUID, today time.Time, nowTime string, limit int) ([]*bookingstore.Booking, error)
	GetRevenueByDay(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]bookingstore.RevenueDataPoint, error)
	GetOccupancyByHourDay(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]bookingstore.OccupancyDataPoint, error)
	GetPaymentSummary(ctx context.Context, complexID uuid.UUID, today time.Time) (*bookingstore.PaymentSummary, error)
	GetDayMoneyTotals(ctx context.Context, complexID uuid.UUID, today time.Time) (*bookingstore.DayMoneyTotals, error)
}

// BookingReminderManager selects bookings due for reminder or confirmation notifications.
type BookingReminderManager interface {
	// Both take the caller's clock rather than reading the database's NOW():
	// the two-hour window is a range between instants, and the instant it is
	// measured from is the one thing a test has to be able to choose.
	GetForReminder2h(ctx context.Context, now time.Time) ([]*bookingstore.Booking, error)
	GetForReminder2hEnriched(ctx context.Context, now time.Time) ([]*bookingstore.CronBooking, error)
	MarkReminderSent2h(ctx context.Context, id uuid.UUID) error
}

// BookingLifecycleManager drives booking state transitions such as expiry, completion and bulk cancellation.
type BookingLifecycleManager interface {
	GetExpiredPendingEnriched(ctx context.Context, expiry time.Duration) ([]*bookingstore.CronBooking, error)
	GetUnpaidPublicPendingEnriched(ctx context.Context, complexID uuid.UUID) ([]*bookingstore.CronBooking, error)
	HasActiveBookings(ctx context.Context, complexID uuid.UUID) (bool, error)
	HasBookingsOtherThanUnpaidHolds(ctx context.Context, complexID uuid.UUID) (bool, error)
	HasActiveBookingsByCourt(ctx context.Context, courtID uuid.UUID) (bool, error)
	CompletePastBookings(ctx context.Context) ([]uuid.UUID, error)
	CancelFutureByComplex(ctx context.Context, complexID uuid.UUID) error
}

// BookingRefundIntentManager is the reconciliation sweep's store layer
// (refund-intent-durability spec): finding a cancellation whose refund-intent
// marker has stood past its grace period, claiming it exclusively for one
// sweep run, and clearing it once the refund path is done. Separate from
// BookingUpdater, whose single Update method is the ordinary write path every
// other booking mutation already uses.
type BookingRefundIntentManager interface {
	GetRefundIntentOrphans(ctx context.Context, olderThan time.Duration, limit int) ([]*bookingstore.Booking, error)
	ClaimRefundIntent(ctx context.Context, id uuid.UUID, seen time.Time) error
	ClearRefundIntent(ctx context.Context, id uuid.UUID) error
	MarkRefundIntent(ctx context.Context, id uuid.UUID) error
	SetRefundIntentCause(ctx context.Context, id uuid.UUID, cause string) error
}

// BookingHoldManager is the storefront's slot hold (POST /book/holds): the
// pending visitor booking taken when a court is picked, before anybody is
// named, and the three ways it ends — converted by POST /book, released by the
// visitor (at once, or a grace after they left the page unless they come back),
// or deleted once its payment window has passed.
type BookingHoldManager interface {
	InsertHold(ctx context.Context, booking *bookingstore.Booking, tokenHash []byte, ip string, maxPerIP int) error
	GetHold(ctx context.Context, tokenHash []byte) (*bookingstore.Booking, error)
	ConvertHold(ctx context.Context, booking *bookingstore.Booking, tokenHash []byte) error
	ReleaseHold(ctx context.Context, tokenHash []byte) (freed bookingstore.ReleasedHold, released bool, err error)
	RequestHoldRelease(ctx context.Context, tokenHash []byte) error
	ReclaimHold(ctx context.Context, tokenHash []byte) (createdAt time.Time, err error)
	ReleaseLeftHolds(ctx context.Context, grace time.Duration) ([]bookingstore.ReleasedHold, error)
	DeleteExpiredHolds(ctx context.Context, expiry time.Duration) ([]bookingstore.ReleasedHold, error)
	DeleteComplexHolds(ctx context.Context, complexID uuid.UUID) error
}

// BookingHoldExpiryManager is the record of storefront bookings cancelled only
// because their payment window ran out (bookingstore hold_expiry.go): written
// by the release sweep's expiry, read back so each one is asked about with
// MercadoPago once. A visitor's release is recorded there too
// (CancelReleasedCheckout), asked about once more but never reopened.
type BookingHoldExpiryManager interface {
	ExpireHold(ctx context.Context, booking *bookingstore.Booking) error
	CancelReleasedCheckout(ctx context.Context, booking *bookingstore.Booking) error
	ExpiredHoldsToReconcile(ctx context.Context, lookback time.Duration, limit, maxFailures int) ([]*bookingstore.CronBooking, error)
	MarkHoldReconciled(ctx context.Context, bookingID uuid.UUID) error
	RecordHoldReconcileFailure(ctx context.Context, bookingID uuid.UUID) (int, error)
	ExtendHold(ctx context.Context, bookingID, complexID uuid.UUID, liveFor, window time.Duration) error
	PaymentsLapsingSoon(ctx context.Context, window, ahead, lookback time.Duration, limit int) ([]*bookingstore.CronBooking, error)
}

// BookingStore composes every booking-related store capability.
type BookingStore interface {
	BookingHoldManager
	BookingHoldExpiryManager
	BookingCreator
	BookingReader
	BookingUpdater
	BookingStatsQuerier
	BookingReminderManager
	BookingLifecycleManager
	BookingRefundIntentManager
}

// ---------------------------------------------------------------------------
// ClientStore — segregated by responsibility
// ---------------------------------------------------------------------------

// ClientCRUD defines create, read and update operations for clients.
type ClientCRUD interface {
	Insert(ctx context.Context, client *clientstore.Client) error
	GetByID(ctx context.Context, id uuid.UUID) (*clientstore.Client, error)
	GetByComplex(ctx context.Context, complexID uuid.UUID, search string, filters data.Filters) ([]*clientstore.Client, data.Metadata, error)
	Update(ctx context.Context, client *clientstore.Client) error
}

// ClientLookup resolves clients by phone, creating one when none exists.
type ClientLookup interface {
	// allowNameUpdate is what tells the authenticated owner-booking caller
	// apart from the public, unauthenticated one on a phone match — see
	// clientstore.Store.GetOrCreate's own comment for why the two must not share
	// one answer.
	GetOrCreate(ctx context.Context, complexID uuid.UUID, firstName, lastName, phone, email string, allowNameUpdate bool) (*clientstore.Client, error)
	GetByPhone(ctx context.Context, complexID uuid.UUID, phone string) (*clientstore.Client, error)
}

// ClientMetrics computes client-related counters and insights for a complex.
type ClientMetrics interface {
	IncrementNoShows(ctx context.Context, clientID uuid.UUID) error
	CountByComplex(ctx context.Context, complexID uuid.UUID) (int, error)
	GetInsights(ctx context.Context, complexID uuid.UUID, today time.Time) (*clientstore.ClientInsights, error)
}

// ClientStore composes every client-related store capability.
type ClientStore interface {
	ClientCRUD
	ClientLookup
	ClientMetrics
}

// ---------------------------------------------------------------------------
// PaymentStore — segregated into reader/writer
// ---------------------------------------------------------------------------

// PaymentReader looks up payments by booking or MercadoPago payment ID.
type PaymentReader interface {
	GetByBookingID(ctx context.Context, bookingID uuid.UUID) (*paymentstore.Payment, error)
	ListByBookingID(ctx context.Context, bookingID uuid.UUID) ([]*paymentstore.Payment, error)
	GetByMPPaymentID(ctx context.Context, mpPaymentID string) (*paymentstore.Payment, error)
}

// PaymentWriter creates and updates payments, including atomic booking confirmation.
type PaymentWriter interface {
	Insert(ctx context.Context, payment *paymentstore.Payment) error
	InsertAndConfirmBooking(ctx context.Context, payment *paymentstore.Payment, booking *bookingstore.Booking) error
	ConfirmWebhookPayment(ctx context.Context, payment *paymentstore.Payment, booking *bookingstore.Booking) error
	Update(ctx context.Context, payment *paymentstore.Payment) error
	// UpdateUnlessRefundPending and RecordWebhookRefund are the webhook's refund
	// writes; see payments.PaymentWriter.
	UpdateUnlessRefundPending(ctx context.Context, payment *paymentstore.Payment) (written bool, err error)
	RecordWebhookRefund(ctx context.Context, payment *paymentstore.Payment, booking *bookingstore.Booking) (written bool, err error)
	// RecordRejection writes a rejected attempt's id and decline reason only
	// onto a row still unpaid; see payments.PaymentWriter.
	RecordRejection(ctx context.Context, payment *paymentstore.Payment) (written bool, err error)
}

// PaymentRefunder runs the refund lifecycle: claim, then call the provider, then
// record the outcome. Each method is its own short committed transaction, so no
// database resource is held while MercadoPago is being called.
//
// It is separate from PaymentWriter because a refund spans three tables — the
// payment, its booking and the attempt record — which is a different
// responsibility from writing a payment row.
type PaymentRefunder interface {
	ClaimRefund(ctx context.Context, paymentID uuid.UUID) (*paymentstore.RefundClaim, error)
	// InsertAndClaimRefund records a new payment and claims its refund in one
	// transaction; see payments.RefundStore.
	InsertAndClaimRefund(ctx context.Context, payment *paymentstore.Payment) (*paymentstore.RefundClaim, error)
	// ClaimRefundWithCause and InsertAndClaimRefundWithCause store why the
	// webhook refunded on its own with the attempt; see payments.RefundStore.
	ClaimRefundWithCause(ctx context.Context, paymentID uuid.UUID, cause paymentstore.RefundCause) (*paymentstore.RefundClaim, error)
	InsertAndClaimRefundWithCause(ctx context.Context, payment *paymentstore.Payment, cause paymentstore.RefundCause) (*paymentstore.RefundClaim, error)
	// manualOwedCentavos is the booking's still-outstanding cash/transfer
	// balance; see the identical parameter on payments.PaymentStore.
	RecordRefundSuccess(ctx context.Context, claim paymentstore.RefundClaim, manualOwedCentavos int) (refundTotal int, err error)
	RecordRefundFailure(ctx context.Context, claim paymentstore.RefundClaim, cause string) (exhausted bool, err error)
	// RecordManualRefund closes out a partial_refund booking's remaining
	// cash/transfer rows once the owner confirms they returned that money by
	// hand, in one transaction with the booking write. See
	// internal/bookings/actions.go ManualRefund.
	RecordManualRefund(ctx context.Context, bookingID uuid.UUID) (returnedCentavos int, err error)
}

// PaymentRegistrationLedger is the ledger side of open-play event sign-ups: the
// payments of a registration, and settling an approved payment against it.
type PaymentRegistrationLedger interface {
	ListByRegistrationID(ctx context.Context, registrationID uuid.UUID) ([]*paymentstore.Payment, error)
	ConfirmRegistrationPayment(ctx context.Context, payment *paymentstore.Payment, registrationID uuid.UUID) error
}

// PaymentStore composes payment read, write and refund access.
type PaymentStore interface {
	PaymentReader
	PaymentWriter
	PaymentRefunder
	PaymentRegistrationLedger
}

// ---------------------------------------------------------------------------
// FailedRefundStore — the queue of refunds still owed to a client
// ---------------------------------------------------------------------------

// FailedRefundQueue records a refund attempt and drives it to a terminal state.
// It is the whole of what the refund sweeper needs.
type FailedRefundQueue interface {
	Insert(ctx context.Context, fr *paymentstore.FailedRefund) error
	GetPendingDue(ctx context.Context) ([]*paymentstore.FailedRefund, error)
	MarkProcessing(ctx context.Context, id uuid.UUID) error
	MarkResolved(ctx context.Context, id uuid.UUID) error
	MarkExhausted(ctx context.Context, id uuid.UUID) error
	IncrementRetry(ctx context.Context, id uuid.UUID, retryCount int, errMsg string) error
}

// FailedRefundPruner drops attempts that were resolved long enough ago to have no
// forensic value left. It is separated from the queue for the reason
// WebhookEventPruner is: retention is a cron job's business rather than the
// sweeper's, and the two have no caller in common.
type FailedRefundPruner interface {
	DeleteResolved(ctx context.Context, olderThan time.Duration) (int64, error)
}

// FailedRefundStore composes working and pruning the refund retry queue.
type FailedRefundStore interface {
	FailedRefundQueue
	FailedRefundPruner
}

// ---------------------------------------------------------------------------
// WebhookEventStore — the durable inbox for provider notifications
// ---------------------------------------------------------------------------

// WebhookEventRecorder records a delivered event. It is separated from the rest
// because it is the only part the HTTP handler needs: the endpoint records the
// event and answers, and everything after that is the worker's problem.
type WebhookEventRecorder interface {
	Insert(ctx context.Context, e *paymentstore.WebhookEvent) error
}

// WebhookEventWorker drives a recorded event to a terminal state, with the same
// claim/retry vocabulary the failed-refund queue uses.
type WebhookEventWorker interface {
	GetPendingDue(ctx context.Context) ([]*paymentstore.WebhookEvent, error)
	Claim(ctx context.Context, id uuid.UUID) (claimed bool, err error)
	MarkProcessed(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, cause string) (exhausted bool, err error)
}

// WebhookEventPruner drops processed events once they are old enough to have no
// forensic value left.
type WebhookEventPruner interface {
	DeleteProcessed(ctx context.Context, olderThan time.Duration) (int64, error)
}

// WebhookEventStore composes recording, working and pruning webhook events.
type WebhookEventStore interface {
	WebhookEventRecorder
	WebhookEventWorker
	WebhookEventPruner
}

// ---------------------------------------------------------------------------
// SlotLockStore — already well-sized
// ---------------------------------------------------------------------------

// SlotLockStore manages short-lived locks that reserve a court slot during checkout.
type SlotLockStore interface {
	AcquireLock(ctx context.Context, courtID uuid.UUID, date time.Time, startTime, endTime string, bookingID *uuid.UUID, holder string, ttl time.Duration) error
	ReleaseLock(ctx context.Context, courtID uuid.UUID, date time.Time, startTime string) error
	ReleaseHeldLock(ctx context.Context, courtID uuid.UUID, date time.Time, startTime, holder string) error
	ReleaseByBooking(ctx context.Context, bookingID uuid.UUID) error
	CleanExpired(ctx context.Context) (int64, error)
}

// ---------------------------------------------------------------------------
// AuditStore — the trail, written by every module and read by two
// ---------------------------------------------------------------------------

// AuditStore records and reads the audit trail.
//
// It is its own field because the trail has one writer, every module in the
// application, and one reader, a venue's own trail.
type AuditStore interface {
	// InsertAuditLog takes its two values as already-encoded JSON: the caller
	// encodes on its own goroutine so the background write never reads a struct
	// the caller still owns.
	InsertAuditLog(ctx context.Context, userID, complexID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldJSON, newJSON []byte, ipAddr string) error
	ListAuditLogs(ctx context.Context, complexID *uuid.UUID, entityType string, filters data.Filters) ([]*auditstore.AuditLogRow, data.Metadata, error)
}

// ---------------------------------------------------------------------------
// EventStore — open-play events ("canchas abiertas") and their sign-ups
// ---------------------------------------------------------------------------

// EventWriter creates and cancels events.
type EventWriter interface {
	CreateEvent(ctx context.Context, e *eventstore.Event, courtIDs []uuid.UUID) error
	CancelEvent(ctx context.Context, id, by uuid.UUID, reason *string) (*eventstore.Event, []uuid.UUID, error)
}

// EventReader reads events with their courts and spot counts.
type EventReader interface {
	GetEvent(ctx context.Context, id uuid.UUID) (*eventstore.Event, error)
	ListEvents(ctx context.Context, complexID uuid.UUID, from, to time.Time, includeCancelled bool) ([]*eventstore.Event, error)
}

// RegistrationStore is the sign-ups of events: a person's spot, held while they
// pay, confirmed by the payment and released by a cancellation or by running
// out.
type RegistrationStore interface {
	SignUp(ctx context.Context, in eventstore.SignUpInput) (*eventstore.Registration, string, error)
	GetRegistration(ctx context.Context, id uuid.UUID) (*eventstore.Registration, error)
	GetRegistrationByToken(ctx context.Context, plaintext string) (*eventstore.Registration, error)
	ListRegistrations(ctx context.Context, eventID uuid.UUID, liveOnly bool) ([]*eventstore.RegistrationRow, error)
	CancelRegistration(ctx context.Context, id uuid.UUID, by string) (*eventstore.Registration, error)
	CancelByParticipant(ctx context.Context, id uuid.UUID, refundOwed bool) (*eventstore.ParticipantCancel, error)
	CancelByOwner(ctx context.Context, id uuid.UUID) (*eventstore.ParticipantCancel, error)
	ExpireHolds(ctx context.Context) ([]eventstore.ExpiredHold, error)
	OwnerCancelledStillPaid(ctx context.Context, grace time.Duration, limit int) ([]eventstore.PendingRefund, error)
	// DuePaymentChecks, ClosePaymentCheck and DeferPaymentCheck are the expired
	// holds MercadoPago is still to be asked about, before anyone is told the
	// spot expired.
	DuePaymentChecks(ctx context.Context, limit int) ([]eventstore.PaymentCheck, error)
	ClosePaymentCheck(ctx context.Context, id uuid.UUID) (bool, error)
	DeferPaymentCheck(ctx context.Context, id uuid.UUID) (int, error)
}

// RegistrationReminderManager finds the paid spots due their day-before
// reminder and marks them once it is queued.
type RegistrationReminderManager interface {
	DueReminders(ctx context.Context, now time.Time) ([]eventstore.DueReminder, error)
	MarkReminded(ctx context.Context, id uuid.UUID) error
}

// EventsStore composes every events capability: one concrete store
// (internal/events/store) satisfies all of them.
type EventsStore interface {
	EventWriter
	EventReader
	RegistrationStore
	RegistrationReminderManager
}

// ---------------------------------------------------------------------------
// TournamentsStore — tournaments, their draws, schedules and results
// ---------------------------------------------------------------------------

// TournamentReader reads tournaments with their categories, pairs, groups and
// matches.
type TournamentReader interface {
	Get(ctx context.Context, id uuid.UUID) (*tournamentstore.Tournament, error)
	List(ctx context.Context, complexID uuid.UUID, from, to time.Time, includeCancelled bool) ([]*tournamentstore.Tournament, error)
	Categories(ctx context.Context, tournamentID uuid.UUID) ([]*tournamentstore.Category, error)
	Matches(ctx context.Context, tournamentID uuid.UUID) ([]*tournamentstore.Match, error)
	Category(ctx context.Context, tournamentID, categoryID uuid.UUID) (*tournamentstore.Category, error)
	Detail(ctx context.Context, id uuid.UUID) (*tournamentstore.Detail, error)
	CategoryOfEvent(ctx context.Context, eventID uuid.UUID) (tournamentID, categoryID uuid.UUID, err error)
	PairOf(ctx context.Context, registrationID uuid.UUID) (*tournamentstore.Pair, error)
	DrawGenerated(ctx context.Context, eventID uuid.UUID) (bool, error)
}

// TournamentWriter creates and cancels tournaments and changes their draws.
type TournamentWriter interface {
	Create(ctx context.Context, t *tournamentstore.Tournament, cats []tournamentstore.NewCategory) error
	Cancel(ctx context.Context, id, by uuid.UUID, reason *string) (*tournamentstore.Tournament, error)
	GenerateDraw(ctx context.Context, in tournamentstore.DrawInput) error
	MovePair(ctx context.Context, categoryID, pairA, pairB uuid.UUID) error
	SetResult(ctx context.Context, in tournamentstore.ResultInput) (*tournamentstore.Match, error)
	WithdrawPair(ctx context.Context, registrationID uuid.UUID) error
	Schedule(ctx context.Context, in tournamentstore.ScheduleInput) (*tournamentstore.Match, error)
	Unschedule(ctx context.Context, matchID uuid.UUID) (*tournamentstore.Match, error)
	// SetCourtFee changes what each pair pays per match; ChargeCourtFee and
	// UndoCourtFee collect and take back that fee at the complex, through the cash.
	SetCourtFee(ctx context.Context, categoryID uuid.UUID, fee int) error
	ChargeCourtFee(ctx context.Context, in tournamentstore.ChargeInput) (*tournamentstore.MatchFee, error)
	UndoCourtFee(ctx context.Context, matchID uuid.UUID, side int, by uuid.UUID) error
	// PairHooks is what a pair's sign-up adds to the event sign-up.
	PairHooks(payer, partner tournamentstore.Player) *eventstore.SignUpHooks
}

// MatchReminderManager finds the scheduled matches due their two-hour reminder
// and marks them once it is queued.
type MatchReminderManager interface {
	DueMatchReminders(ctx context.Context, now time.Time) ([]tournamentstore.DueMatch, error)
	MarkMatchReminded(ctx context.Context, matchID uuid.UUID) error
}

// TournamentsStore composes every tournaments capability: one concrete store
// (internal/tournaments/store) satisfies all of them.
type TournamentsStore interface {
	TournamentReader
	TournamentWriter
	MatchReminderManager
}

// ---------------------------------------------------------------------------
// Stores — aggregate of all stores
// ---------------------------------------------------------------------------

// defaultPaymentExpiry is the hold a Config that names none falls back to. It is
// the default of the -booking-payment-expiry flag, and it exists so a zero Config
// cannot be read as "no hold at all" — that would make every unpaid public
// booking stale the instant it is created and stop it holding its slot.
const defaultPaymentExpiry = 10 * time.Minute

// Config is what the stores need from application configuration.
//
// It exists for one value. The slot-holding rule inside the double-booking
// defence (see slot_guard.go) used to carry a hardcoded fifteen minutes while the
// cancellation cron it mirrors ran on the configured payment expiry, so raising
// that flag widened the window in which a booking held no slot and nothing had
// cancelled it yet. Passing the number in makes the two the same by construction.
type Config struct {
	// PaymentExpiry is how long an unpaid public booking keeps its slot. It is
	// the same value cronReleaseExpiredPayments cancels on
	// (-booking-payment-expiry / BOOKING_PAYMENT_EXPIRY).
	PaymentExpiry time.Duration
	// Logger is where the stores report what no caller can be told. Only the
	// advisory-lock release needs it today: see LockModel.
	Logger *slog.Logger
	// Keys is the MercadoPago credential encryption keyring. complexstore.Store and
	// bookingstore.Store use it to seal mp_access_token/mp_refresh_token on write
	// and open them on read (internal/mpcred). A nil Keys is a valid
	// zero value that Seal and Open both refuse — see crypto.Keyring — so a
	// Config built without it fails loudly the first time a credential is
	// touched, rather than storing or returning plaintext.
	Keys *crypto.Keyring
	// PasswordHashCost is the bcrypt cost the user store reports to whoever
	// hashes a password. Zero means authstore.DefaultHashCost — see
	// authstore.SetPassword for why this is configuration rather than a
	// package variable.
	PasswordHashCost int
	// LinkTokenBuffer is added to a booking's end time to compute a booking
	// link token's expires_at. bookingstore.Store.InsertSafe and
	// booklinkstore.Store.Mint's callers both use it. Zero falls back to
	// defaultLinkTokenBuffer, the same "a zero Config is not a smaller hazard"
	// reasoning PaymentExpiry documents above.
	LinkTokenBuffer time.Duration
}

// paymentExpiry is the configured hold, or the default when none was given.
func (c Config) paymentExpiry() time.Duration {
	if c.PaymentExpiry <= 0 {
		return defaultPaymentExpiry
	}
	return c.PaymentExpiry
}

// defaultLinkTokenBuffer is the hold a Config that names none falls back to —
// the default of the -booking-link-token-buffer flag.
const defaultLinkTokenBuffer = 24 * time.Hour

// linkTokenBuffer is the configured buffer, or the default when none was given.
func (c Config) linkTokenBuffer() time.Duration {
	if c.LinkTokenBuffer <= 0 {
		return defaultLinkTokenBuffer
	}
	return c.LinkTokenBuffer
}

// ---------------------------------------------------------------------------
// CashboxStore — segregated by responsibility (sessions vs. movements)
// ---------------------------------------------------------------------------

// CashSessionStore manages a complex's cash shifts.
type CashSessionStore interface {
	OpenSession(ctx context.Context, s *cashboxstore.CashSession) error
	GetOpenByComplex(ctx context.Context, complexID uuid.UUID) (*cashboxstore.CashSession, error)
	GetByID(ctx context.Context, complexID, sessionID uuid.UUID) (*cashboxstore.CashSession, error)
	ListByComplex(ctx context.Context, complexID uuid.UUID, filters data.Filters) ([]*cashboxstore.CashSession, data.Metadata, error)
	Close(ctx context.Context, complexID, sessionID, closedBy uuid.UUID, countedCash int64, note *string, totals cashboxstore.CloseTotalsFunc) (*cashboxstore.CashSession, error)
}

// CashMovementStore manages the append-only ledger against a session.
type CashMovementStore interface {
	InsertMovement(ctx context.Context, m *cashboxstore.CashMovement) error
	GetMovementByID(ctx context.Context, complexID, movementID uuid.UUID) (*cashboxstore.CashMovement, error)
	ListMovementsBySession(ctx context.Context, complexID, sessionID uuid.UUID) ([]*cashboxstore.CashMovement, error)
	SumBySession(ctx context.Context, complexID, sessionID uuid.UUID) ([]cashboxstore.MovementTotal, error)
}

// CashboxStore composes both — one concrete store (internal/cashbox/store)
// satisfies both halves, the same shape courts' three-port Store does.
type CashboxStore interface {
	CashSessionStore
	CashMovementStore
}

// ---------------------------------------------------------------------------
// ProductStore — segregated by responsibility (catalog vs. stock ledger)
// ---------------------------------------------------------------------------

// ProductCatalog manages a complex's product catalog.
type ProductCatalog interface {
	Insert(ctx context.Context, p *productstore.Product) error
	GetByID(ctx context.Context, complexID, productID uuid.UUID) (*productstore.Product, error)
	ListByComplex(ctx context.Context, complexID uuid.UUID, activeFilter *bool) ([]*productstore.Product, error)
	Update(ctx context.Context, p *productstore.Product, expectedVersion *int) error
}

// ProductStockLedger manages a product's append-only stock ledger.
type ProductStockLedger interface {
	Restock(ctx context.Context, complexID, productID, actorID uuid.UUID, quantity, totalCost int, method string, note *string) (*productstore.Product, *productstore.StockMovement, error)
	Adjust(ctx context.Context, complexID, productID, actorID uuid.UUID, quantity int, reason string, note *string) (*productstore.Product, *productstore.StockMovement, error)
	ListStockMovements(ctx context.Context, complexID, productID uuid.UUID, filters data.Filters) ([]*productstore.StockMovement, data.Metadata, error)
}

// ProductStore composes both — one concrete store (internal/products/store)
// satisfies both halves, the same shape CashboxStore does.
type ProductStore interface {
	ProductCatalog
	ProductStockLedger
}

// ---------------------------------------------------------------------------
// SalesStore
// ---------------------------------------------------------------------------

// SalesStore manages a complex's sales and their line items — one concrete
// store (internal/sales/store), the same as every other domain here.
type SalesStore interface {
	Create(ctx context.Context, complexID, actorID uuid.UUID, items []salestore.ItemInput, method string, note *string) (*salestore.Sale, []*salestore.SaleItem, []salestore.StockWarning, error)
	Checkout(ctx context.Context, complexID, actorID uuid.UUID, items []salestore.ItemInput, bookings []salestore.BookingPaymentInput, method string, note *string) (*salestore.CheckoutResult, error)
	CheckoutOnce(ctx context.Context, complexID, actorID uuid.UUID, key string, items []salestore.ItemInput, bookings []salestore.BookingPaymentInput, method string, note *string) (*salestore.CheckoutResult, error)
	ListBookingPaymentsByEntryIDs(ctx context.Context, complexID uuid.UUID, saleIDs []uuid.UUID) (map[uuid.UUID][]*salestore.BookingPaymentLine, error)
	ListBalancesDue(ctx context.Context, complexID uuid.UUID, day time.Time) ([]*salestore.BalanceDue, error)
	GetByID(ctx context.Context, complexID, saleID uuid.UUID) (*salestore.Sale, error)
	ListItemsBySale(ctx context.Context, complexID, saleID uuid.UUID) ([]*salestore.SaleItem, error)
	ListItemsBySaleIDs(ctx context.Context, complexID uuid.UUID, saleIDs []uuid.UUID) ([]*salestore.SaleItem, error)
	ListByComplex(ctx context.Context, complexID uuid.UUID, sessionID *uuid.UUID, filters data.Filters) ([]*salestore.Sale, data.Metadata, error)
	Void(ctx context.Context, complexID, saleID, actorID uuid.UUID, note *string) (*salestore.VoidResult, error)
}

// Stores aggregates every store interface used by the application.
type Stores struct {
	Users             UserStore
	UserIdentities    UserIdentityStore
	Complexes         ComplexStore
	Instagram         InstagramConnectionStore
	InstagramStories  InstagramStoryStore
	Courts            CourtStore
	Cashbox           CashboxStore
	Products          ProductStore
	Sales             SalesStore
	Bookings          BookingStore
	BookingSeries     BookingSeriesStore
	Events            EventsStore
	Tournaments       TournamentsStore
	BookingLinkTokens BookingLinkTokenStore
	Tokens            TokenStore
	Clients           ClientStore
	Payments          PaymentStore
	EmailVerification EmailVerificationStore
	PasswordReset     PasswordResetStore
	EmailChange       EmailChangeStore
	FailedRefunds     FailedRefundStore
	WebhookEvents     WebhookEventStore
	SlotLocks         SlotLockStore
	Audit             AuditStore
	Reports           reportstore.ReportStore
	Waitlist          WaitlistStore
	PlaceWaitlist     PlaceWaitlistStore
	Leads             RegistrationLeadStore
	Lifecycle         LifecycleStore
	// Campaign is the one-off benefits email's recipients and claims. Remove with the campaign.
	Campaign campaign.Store
	Locks    data.LockStore
	// Jobs is the durable work queue (internal/jobs). It is the one member
	// cmd/api's validateDeps does not require, because a nil one is a valid
	// configuration there: the unit suite builds a Stores by hand with no
	// database behind it and gets the recording in-memory queue instead. New
	// below always builds it, so it is never nil in a deployment — the pool
	// it needs is the pool the process cannot start without.
	Jobs *jobs.Store
}

// New builds a Stores with every store backed by the given connection pool
// and the given configuration.
func New(pool *pgxpool.Pool, cfg Config) Stores {
	return newStores(data.NewDB(pool), cfg)
}

// newStores builds the stores over a handle that already retries.
//
// The raw pool does not reach this function, and that is the point: sqlc's
// generated queries are built against whatever is passed to db.New, so if the
// pool were in scope here it could be handed to db.New by accident and every
// generated query would quietly leave the retry behind. Taking only the
// retrying handle makes that impossible to write, and lets a test drive every
// store — generated queries included — without a database.
func newStores(pooled *data.DB, cfg Config) Stores {
	q := db.New(pooled)
	paymentExpiry := cfg.paymentExpiry()
	// One Payments value serves both the booking panel and a sales checkout's
	// balance lines, so both confirm a payment through the same logic.
	payments := &paymentstore.Payments{DB: pooled, Q: q, PaymentExpiry: paymentExpiry}
	bookings := &bookingstore.Store{DB: pooled, Q: q, PaymentExpiry: paymentExpiry, Keys: cfg.Keys, LinkTokenBuffer: cfg.linkTokenBuffer()}
	return Stores{
		Users:             &authstore.Users{DB: pooled, Q: q, HashCost: cfg.PasswordHashCost},
		UserIdentities:    &authstore.Identities{DB: pooled, Q: q},
		Complexes:         &complexstore.Store{DB: pooled, Q: q, Keys: cfg.Keys},
		Instagram:         &complexstore.InstagramStore{Q: q, Keys: cfg.Keys},
		InstagramStories:  &complexstore.InstagramStoryStore{DB: pooled, Q: q, Keys: cfg.Keys},
		Courts:            &courtstore.Store{DB: pooled, Q: q, PaymentExpiry: paymentExpiry},
		Bookings:          bookings,
		BookingSeries:     bookings,
		Events:            &eventstore.Store{DB: pooled, Q: q, PaymentExpiry: paymentExpiry},
		Tournaments:       &tournamentstore.Store{DB: pooled, Q: q, PaymentExpiry: paymentExpiry},
		BookingLinkTokens: &booklinkstore.Store{DB: pooled},
		Waitlist:          &waitliststore.Store{Q: q},
		PlaceWaitlist:     &waitliststore.PlaceStore{Q: q},
		Leads:             &leadsstore.Store{Q: q},
		Lifecycle:         &lifecyclestore.Store{Q: q},
		Campaign:          &campaignstore.Store{Q: q},
		Tokens:            &authstore.Tokens{DB: pooled, Q: q},
		Clients:           &clientstore.Store{DB: pooled, Q: q},
		Payments:          payments,
		EmailVerification: &authstore.EmailVerifications{DB: pooled, Q: q},
		PasswordReset:     &authstore.PasswordResets{DB: pooled},
		EmailChange:       &authstore.EmailChanges{DB: pooled},
		FailedRefunds:     &paymentstore.FailedRefunds{DB: pooled},
		WebhookEvents:     &paymentstore.WebhookEvents{DB: pooled},
		Reports:           &reportstore.Store{DB: pooled},
		Locks:             &data.LockModel{DB: pooled, Logger: cfg.Logger},
		SlotLocks:         &bookingstore.SlotLocks{DB: pooled},
		Audit:             &auditstore.Store{DB: pooled},
		Jobs:              &jobs.Store{DB: pooled},
		Cashbox:           &cashboxstore.Store{DB: pooled, Q: q},
		Products:          &productstore.Store{DB: pooled, Q: q},
		Sales:             &salestore.Store{DB: pooled, Q: q, Payments: payments},
	}
}
