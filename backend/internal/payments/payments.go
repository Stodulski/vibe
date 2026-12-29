// Package payments handles money moving in and out: the MercadoPago webhook
// that confirms a booking was paid for, the refunds that follow a
// cancellation, and the retry queue for refunds the provider rejected.
//
// Everything here is driven by MercadoPago rather than by a user, so it is
// written to be safe under retries: MercadoPago delivers a webhook more than
// once, out of order, and sometimes for a payment we have never seen.
package payments

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/stodulski/vibe-server/internal/audit"
	bookingstore "github.com/stodulski/vibe-server/internal/bookings/store"
	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/mp"
	"github.com/stodulski/vibe-server/internal/notifications"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
	"github.com/stodulski/vibe-server/internal/waitlist"
)

// The payment ledger is read, written, and refunded, and the refund half is a
// lifecycle of its own — a durable claim, a provider call made with no
// database resource held, and exactly one recorder closing the attempt out.
// Those are three ports for that reason: a rule that reads the ledger cannot
// reach a refund recorder, and the refund lifecycle is nameable on its own.

// PaymentReader finds a payment.
type PaymentReader interface {
	GetByMPPaymentID(ctx context.Context, mpPaymentID string) (*paymentstore.Payment, error)
	GetByBookingID(ctx context.Context, bookingID uuid.UUID) (*paymentstore.Payment, error)
	ListByBookingID(ctx context.Context, bookingID uuid.UUID) ([]*paymentstore.Payment, error)
}

// PaymentWriter records a payment and the booking state that follows from it.
type PaymentWriter interface {
	// Insert writes a payment row and leaves its booking alone. The duplicate-payment
	// refund is the rule that calls it. The booking domain reaches it through Service
	// too, since a service can only proxy a method its store interface declares.
	Insert(ctx context.Context, p *paymentstore.Payment) error
	Update(ctx context.Context, payment *paymentstore.Payment) error
	InsertAndConfirmBooking(ctx context.Context, payment *paymentstore.Payment, booking *bookingstore.Booking) error
	ConfirmWebhookPayment(ctx context.Context, payment *paymentstore.Payment, booking *bookingstore.Booking) error
	// UpdateUnlessRefundPending and RecordWebhookRefund are Update and
	// ConfirmWebhookPayment for the webhook's record of a refund MercadoPago
	// reports. They write nothing when a claim moved the row to 'refund_pending'
	// after the webhook read it, and report whether they wrote.
	UpdateUnlessRefundPending(ctx context.Context, payment *paymentstore.Payment) (written bool, err error)
	RecordWebhookRefund(ctx context.Context, payment *paymentstore.Payment, booking *bookingstore.Booking) (written bool, err error)
	// RecordRejection writes a rejected attempt's MercadoPago id and decline
	// reason only while the row is still unpaid, and reports whether it wrote:
	// an approved payment that settled the row after the webhook read it keeps
	// its id, so its refund still goes to the money that was captured.
	RecordRejection(ctx context.Context, payment *paymentstore.Payment) (written bool, err error)
}

// RefundStore is the refund lifecycle, in the order it runs. ClaimRefund
// commits a durable reservation, the provider is then called with no database
// resource held, and exactly one of the two recorders closes the attempt out.
type RefundStore interface {
	ClaimRefund(ctx context.Context, paymentID uuid.UUID) (*paymentstore.RefundClaim, error)
	// ClaimRefundWithCause is ClaimRefund for a refund the webhook makes on its
	// own: the cause is stored with the attempt, so the retry job that may finish
	// it tells the person the same reason.
	ClaimRefundWithCause(ctx context.Context, paymentID uuid.UUID, cause paymentstore.RefundCause) (*paymentstore.RefundClaim, error)
	// InsertAndClaimRefundWithCause records a new payment and claims its refund in
	// one transaction, for a duplicate payment that is refunded as it is
	// recorded, storing why with the attempt.
	InsertAndClaimRefundWithCause(ctx context.Context, payment *paymentstore.Payment, cause paymentstore.RefundCause) (*paymentstore.RefundClaim, error)
	// manualOwedCentavos is the booking's cash/transfer balance still owed by
	// hand — computed by manualBalance or manualOwedForBooking — so the
	// booking is written 'partial_refund' rather than 'refunded' whenever this
	// refund settles the automatic half but leaves that balance outstanding.
	RecordRefundSuccess(ctx context.Context, claim paymentstore.RefundClaim, manualOwedCentavos int) (refundTotal int, err error)
	RecordRefundFailure(ctx context.Context, claim paymentstore.RefundClaim, cause string) (exhausted bool, err error)
	// RecordManualRefund is used by no rule in this module, for the same
	// reason Insert is not: the booking domain proxies it through Service.
	RecordManualRefund(ctx context.Context, bookingID uuid.UUID) (returnedCentavos int, err error)
}

// PaymentStore is all three together: one concrete store implements them, and
// the composition is what Dependencies takes, so a caller still passes one
// value.
type PaymentStore interface {
	PaymentReader
	PaymentWriter
	RefundStore
}

// BookingStore is the booking side of confirming and cancelling.
type BookingStore interface {
	GetByID(ctx context.Context, id uuid.UUID) (*bookingstore.Booking, error)
	Update(ctx context.Context, booking *bookingstore.Booking) error
	// MarkManualBalanceOwed moves refund_status from 'none' to 'partial' and
	// writes nothing else (see markManualBalanceOwed in refund.go).
	MarkManualBalanceOwed(ctx context.Context, booking *bookingstore.Booking) error
}

// RefundIntentStore is the reconciliation sweep's store layer
// (refund-intent-durability spec): finding an orphaned refund intent,
// claiming it exclusively for one sweep run, and clearing it once
// AutoRefundIfPaid is done with a booking. Kept separate from BookingStore
// above, which stays its ordinary two methods — the sweep queue is a
// different responsibility from confirming and cancelling, the same
// separation FailedRefundStore already draws from PaymentStore.
type RefundIntentStore interface {
	GetRefundIntentOrphans(ctx context.Context, olderThan time.Duration, limit int) ([]*bookingstore.Booking, error)
	ClaimRefundIntent(ctx context.Context, id uuid.UUID, seen time.Time) error
	ClearRefundIntent(ctx context.Context, id uuid.UUID) error
	MarkRefundIntent(ctx context.Context, id uuid.UUID) error
	SetRefundIntentCause(ctx context.Context, id uuid.UUID, cause string) error
}

// LinkMinter mints a fresh access token for a booking. It is this module's
// only use of the booking-link-token store (internal/data/booking_link_tokens.go):
// the webhook-confirmation path runs in a separate request from the booking's
// own insert (which already minted its own token via InsertSafe), so it
// cannot reuse that mint and has to make its own — see design.md's "two live
// tokens" consequence. Declared here, by the consumer, one method, matching
// this codebase's other narrow consumer-declared interfaces (e.g. bookings.Refunder).
type LinkMinter interface {
	Mint(ctx context.Context, bookingID uuid.UUID, expiresAt time.Time) (plaintext string, err error)
}

// ClientStore is the client side: a confirmed booking names them in its
// notification.
type ClientStore interface {
	GetByID(ctx context.Context, id uuid.UUID) (*clientstore.Client, error)
}

// ComplexReader supplies the complex, including the seller credentials a
// refund has to be issued against.
type ComplexReader interface {
	GetByID(ctx context.Context, id uuid.UUID) (*complexstore.Complex, error)
	// RefreshMPCredentials renews the seller's MercadoPago credentials and
	// returns the access token to use; staleAccessToken is the one MercadoPago
	// just refused. See complexes.Service.
	RefreshMPCredentials(ctx context.Context, complexID uuid.UUID, staleAccessToken string) (string, error)
}

// CourtReader supplies the court named in a confirmation message.
type CourtReader interface {
	GetByID(ctx context.Context, id uuid.UUID) (*courtstore.Court, error)
}

// FailedRefundStore is the queue of refunds still owed to a client.
//
// It is only read and claimed here. Rows are created by ClaimRefund and closed by
// RecordRefundSuccess / RecordRefundFailure, because an attempt has to be written
// and resolved in the same transaction as the money state it describes — which is
// exactly what this module used to get wrong by issuing them as separate calls.
type FailedRefundStore interface {
	GetPendingDue(ctx context.Context) ([]*paymentstore.FailedRefund, error)
	MarkProcessing(ctx context.Context, id uuid.UUID) error
}

// WebhookEventStore is the durable inbox of provider notifications.
//
// The endpoint records an event through it and commits before answering 200, so
// the acknowledgement means "this is ours now" rather than "the bytes arrived".
// Everything after that point works from the committed row: a failure requeues
// it instead of dropping it with the goroutine that hit the failure.
type WebhookEventStore interface {
	Insert(ctx context.Context, e *paymentstore.WebhookEvent) error
	GetPendingDue(ctx context.Context) ([]*paymentstore.WebhookEvent, error)
	Claim(ctx context.Context, id uuid.UUID) (claimed bool, err error)
	MarkProcessed(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, cause string) (exhausted bool, err error)
}

// Locker provides the advisory lock that makes webhook handling idempotent
// across instances.
type Locker interface {
	TryAdvisory(ctx context.Context, key string) (acquired bool, release func(), err error)
}

// Provider is the MercadoPago client.
type Provider interface {
	VerifyWebhookSignature(r *http.Request, dataID string) error
	GetPayment(ctx context.Context, paymentID string, caller mp.Caller) (*mp.Payment, error)
	RefundPayment(ctx context.Context, paymentID string, amount float64, idempotencyKey string, caller mp.Caller) (*mp.Refund, error)
}

// Notifier tells the client what happened to their money.
type Notifier interface {
	// BookingConfirmed and DepositRefunded return an error when the client's
	// notice was not queued, for the caller to report with the booking.
	BookingConfirmed(c notifications.BookingConfirmation) error
	DepositRefunded(r notifications.Refund) error
	OwnerBookingRefunded(r notifications.OwnerBookingRefund)
	// OwnerDuplicatePaymentRefunded tells the owner a client's second payment
	// on a live booking went back on its own.
	OwnerDuplicatePaymentRefunded(r notifications.OwnerDuplicatePaymentRefund)
	// RefundOwedByVenue tells the client and the owner that money is owed back
	// by hand, once nothing automatic can return it.
	RefundOwedByVenue(r notifications.RefundOwed)
}

// SlotFreedNotifier hears about a slot that a refund put back on sale when it
// cancelled a live booking. waitlist.Service is the production implementation.
type SlotFreedNotifier interface {
	SlotFreed(ctx context.Context, freed waitlist.Freed)
}

// Broadcaster pushes a booking change to the owner's open dashboards.
type Broadcaster interface {
	PublishBookingChanged(complexID uuid.UUID)
}

// Recorder is the audit trail this module writes to.
//
// It is declared here, by the consumer, matching internal/bookings,
// internal/courts and internal/complexes — the module depends on one method,
// not on the audit package's Recorder type.
type Recorder interface {
	Record(e audit.Entry)
}

// Config is what this module needs from application configuration.
type Config struct {
	// PublicURL is the public storefront origin the cancellation and book links
	// sent to clients are built on; see config.Config.PublicBaseURL.
	PublicURL string
	// CancellationGracePeriod is how long after booking a client may cancel
	// and still be refunded, regardless of the complex's window.
	CancellationGracePeriod time.Duration
	// LinkTokenBuffer is added to a booking's end time to compute the
	// expires_at of the token this module mints on webhook confirmation.
	// Same value bookingstore.Store.InsertSafe uses for its own mint
	// (stores.Config.LinkTokenBuffer) — both come from the one
	// -booking-link-token-buffer flag.
	LinkTokenBuffer time.Duration
}

// Service holds this module's rules: how a provider notification becomes a
// confirmed booking, how a cancellation gives captured money back, and what a
// refund the provider refused is owed to the client. Every store call, every
// provider call and every audit entry of the payment domain goes through it.
//
// It is also where the background entrypoints live — the schedulers in cmd/api
// call them directly, because none of them is an HTTP concern.
type Service struct {
	// The three ledger ports, all satisfied by the one store Dependencies
	// carries. They are separate fields so a rule reads through the port it
	// actually needs: what a call site touches is visible at the call site.
	payments      PaymentReader
	ledger        PaymentWriter
	refunds       RefundStore
	bookings      BookingStore
	clients       ClientStore
	complexes     ComplexReader
	courts        CourtReader
	failedRefunds FailedRefundStore
	webhookEvents WebhookEventStore
	refundIntents RefundIntentStore
	linkTokens    LinkMinter
	locks         Locker
	provider      Provider
	notify        Notifier
	// The three ports of open-play event sign-ups (see registration.go). Each is
	// nil in a service that was not wired for them, which then drops a
	// registration payment with a log line instead of acting on it.
	registrationLedger RegistrationLedger
	registrations      RegistrationReader
	registrationNotify RegistrationNotifier
	waitlist           SlotFreedNotifier
	realtime           Broadcaster
	audit              Recorder
	logger             *slog.Logger
	cfg                Config
	// run schedules background work on the application's tracked goroutines.
	run func(func())
}

// Dependencies groups what NewService needs, because the list is long enough
// that a positional call would be unreadable and easy to mis-order.
type Dependencies struct {
	Payments      PaymentStore
	Bookings      BookingStore
	Clients       ClientStore
	Complexes     ComplexReader
	Courts        CourtReader
	FailedRefunds FailedRefundStore
	WebhookEvents WebhookEventStore
	RefundIntents RefundIntentStore
	LinkTokens    LinkMinter
	Locks         Locker
	Provider      Provider
	Notify        Notifier
	// RegistrationLedger, Registrations and RegistrationNotify wire open-play
	// event sign-ups. All three or none.
	RegistrationLedger RegistrationLedger
	Registrations      RegistrationReader
	RegistrationNotify RegistrationNotifier
	Realtime           Broadcaster
	Audit              Recorder
	Logger             *slog.Logger
	Run                func(func())
	Waitlist           SlotFreedNotifier
}

// NewService returns a Service backed by the given dependencies.
func NewService(d Dependencies, cfg Config) *Service {
	// A nil recorder is refused here rather than left to panic at the first
	// refund — or, worse, made nil-safe. An audit trail that silently drops
	// entries is the one kind of broken this table cannot survive: it still
	// answers every query, and every answer is short. Failing at construction
	// is what makes "there is no entry" mean "it did not happen".
	if d.Audit == nil {
		panic("payments: NewService needs an audit recorder; the money path's entries are not optional")
	}
	return &Service{
		payments:           d.Payments,
		ledger:             d.Payments,
		refunds:            d.Payments,
		bookings:           d.Bookings,
		clients:            d.Clients,
		complexes:          d.Complexes,
		courts:             d.Courts,
		failedRefunds:      d.FailedRefunds,
		webhookEvents:      d.WebhookEvents,
		refundIntents:      d.RefundIntents,
		linkTokens:         d.LinkTokens,
		locks:              d.Locks,
		provider:           d.Provider,
		notify:             d.Notify,
		registrationLedger: d.RegistrationLedger,
		registrations:      d.Registrations,
		registrationNotify: d.RegistrationNotify,
		waitlist:           d.Waitlist,
		realtime:           d.Realtime,
		audit:              d.Audit,
		logger:             d.Logger,
		cfg:                cfg,
		run:                d.Run,
	}
}

// Handler serves the payment webhook. It caps the body, verifies MercadoPago's
// signature and decides what the provider is told; the delivery itself and
// everything that follows from it belong to the Service.
type Handler struct {
	svc *Service
	// provider is held for VerifyWebhookSignature alone: the signature is an
	// HTTP concern — it is computed over the request — so it is checked here,
	// before a single byte reaches the service.
	provider Provider
	respond  *httpx.Responder
	logger   *slog.Logger
}

// NewHandler returns a Handler backed by the given service.
func NewHandler(svc *Service, provider Provider, respond *httpx.Responder, logger *slog.Logger) *Handler {
	return &Handler{
		svc:      svc,
		provider: provider,
		respond:  respond,
		logger:   logger,
	}
}

// ---------------------------------------------------------------------------
// The payment ledger, as the booking domain reads and writes it
// ---------------------------------------------------------------------------
//
// Each carries the store's own signature, so *Service satisfies the
// bookings.PaymentStore interface that domain declares for itself. A method
// that only proxies the store is deliberate: the point is that the entry point
// into this domain is the service, so a rule added later lands in one place.

// GetByMPPaymentID reads the ledger row a MercadoPago payment was recorded
// as, data.ErrRecordNotFound when none was: what the events sweep checks after
// handing a payment over, to tell a refused payment from a recorded one.
func (s *Service) GetByMPPaymentID(ctx context.Context, mpPaymentID string) (*paymentstore.Payment, error) {
	return s.payments.GetByMPPaymentID(ctx, mpPaymentID)
}

// ListByRegistrationID reads every ledger row of an event registration, oldest
// first, for the events domain, which finds a sign-up's checkout in it.
func (s *Service) ListByRegistrationID(ctx context.Context, regID uuid.UUID) ([]*paymentstore.Payment, error) {
	return s.registrationLedger.ListByRegistrationID(ctx, regID)
}

// Insert records a payment. Exported for bookings, which creates the pending
// MercadoPago row and the owner's cash/transfer rows.
func (s *Service) Insert(ctx context.Context, p *paymentstore.Payment) error {
	return s.ledger.Insert(ctx, p)
}

// GetByBookingID returns a booking's MercadoPago-preferred payment row.
// Exported for bookings.
func (s *Service) GetByBookingID(ctx context.Context, bookingID uuid.UUID) (*paymentstore.Payment, error) {
	return s.payments.GetByBookingID(ctx, bookingID)
}

// ListByBookingID returns a booking's whole payment ledger. Exported for
// bookings, whose detail view and cancellation preview both read every row.
func (s *Service) ListByBookingID(ctx context.Context, bookingID uuid.UUID) ([]*paymentstore.Payment, error) {
	return s.payments.ListByBookingID(ctx, bookingID)
}

// InsertAndConfirmBooking records a payment and confirms its booking in one
// transaction. Exported for bookings, whose counter-payment path uses it.
func (s *Service) InsertAndConfirmBooking(ctx context.Context, payment *paymentstore.Payment, booking *bookingstore.Booking) error {
	return s.ledger.InsertAndConfirmBooking(ctx, payment, booking)
}

// RecordManualRefund closes out a partial refund's remaining cash/transfer
// rows. Exported for bookings, which is where the owner confirms they handed
// the money back.
func (s *Service) RecordManualRefund(ctx context.Context, bookingID uuid.UUID) (int, error) {
	return s.refunds.RecordManualRefund(ctx, bookingID)
}
