package payments

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/getsentry/sentry-go"
	"github.com/stodulski/vibe-server/internal/audit"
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
	"github.com/stodulski/vibe-server/internal/pricing"
	"github.com/stodulski/vibe-server/internal/waitlist"
)

// stubPayments stands in for the payment store. Every step of the refund
// lifecycle can be made to fail: the old stub hardcoded a successful commit, which
// is precisely why a flow that lost refunds on a failed commit shipped green.
type stubPayments struct {
	byMPID    *paymentstore.Payment
	byBooking *paymentstore.Payment
	// byBookingAll is the whole ledger a test has seeded, in insertion order —
	// what ListByBookingID answers with. Existing tests only ever set
	// byBooking directly (bypassing remember), so ListByBookingID falls back to
	// treating that single row as the whole ledger when byBookingAll is empty,
	// which keeps every single-row fixture correct without having to touch it.
	byBookingAll []*paymentstore.Payment
	// listErr fails ListByBookingID, standing in for the database being
	// unavailable while the refund path is summing every payment row.
	listErr error

	mpIDErr    error
	bookingErr error
	// claimErr refuses the claim, standing in for a payment another path already
	// holds or for the database being unavailable.
	claimErr error
	// claimErrFor refuses the claim of these payments only.
	claimErrFor map[uuid.UUID]error
	// onClaim runs when a claim commits, standing in for what the real claim
	// does inside its transaction, such as clearing the refund-intent marker.
	onClaim func()
	// insertErr fails InsertAndConfirmBooking, standing in for the database being
	// unavailable — the same condition that makes a refund fail.
	insertErr error
	// insertRowErr fails Insert, the plain row write a duplicate payment is recorded
	// with. It is apart from insertErr, which fails the write that confirms a booking.
	insertRowErr error
	// confirmErr fails ConfirmWebhookPayment, standing in for the database being
	// unavailable while a captured payment is being written against its booking.
	// A stub that always confirms is how an unretryable confirmation would ship
	// green.
	confirmErr error
	// slotErr stands in for the confirmation-time slot guard, which refuses to
	// confirm a booking whose slot was taken while its payment was in flight. It
	// applies only to a write that would confirm the booking, exactly as the real
	// guard does, so the refund path — which records the same payment against a
	// cancelled booking — still goes through.
	slotErr error
	// successErr fails RecordRefundSuccess after the provider already moved the
	// money, so a test can reach the refunded-but-not-recorded path.
	successErr error
	// failureErr fails RecordRefundFailure, so the requeue itself can be broken.
	failureErr error
	// exhausted makes RecordRefundFailure report the retry budget spent.
	exhausted bool
	// claimAmount is what a claim reserves; a zero value means the usual deposit.
	claimAmount int
	// claimedMeanwhile stands in for a ClaimRefund that committed between the
	// webhook's read of the row and its refund write: the conditional writes
	// (UpdateUnlessRefundPending, RecordWebhookRefund) then write nothing.
	claimedMeanwhile bool

	updated   *paymentstore.Payment
	inserted  *paymentstore.Payment
	confirmed *paymentstore.Payment

	// byRegistration is the ledger of the event registration a test is about;
	// regConfirmErr and regConfirmed stand in for ConfirmRegistrationPayment.
	byRegistration []*paymentstore.Payment
	regConfirmErr  error
	regConfirmed   *paymentstore.Payment

	// insertedBooking and confirmedBooking are the booking as the store was
	// handed it, copied rather than aliased. The callers mutate the booking they
	// pass and go on using it afterwards, so a pointer here would report the
	// state at the end of the flow rather than the state that was committed —
	// and "committed together with the payment" is exactly the question the
	// refund-intent marker is asked.
	insertedBooking  *bookingstore.Booking
	confirmedBooking *bookingstore.Booking

	// insertedRows is every row this store was asked to create. `inserted` only
	// remembers the last one, so it cannot tell one insert from two — which is
	// exactly the question a redelivery has to answer.
	insertedRows []*paymentstore.Payment

	// manualRefunds and manualRefundAmount back the cross-domain proxy above.
	manualRefunds      int
	manualRefundAmount int

	claimed         []uuid.UUID
	recordedSuccess []paymentstore.RefundClaim
	// recordedSuccessManualOwed is the manualOwedCentavos each RecordRefundSuccess
	// call carried, index-aligned with recordedSuccess — so a test can assert the
	// caller actually threaded the booking's manual balance through rather than
	// always passing zero.
	recordedSuccessManualOwed []int
	recordedFailure           []recordedFailure
}

// recordedFailure is one requeued attempt and the reason given for it.
type recordedFailure struct {
	claim paymentstore.RefundClaim
	cause string
}

func (s *stubPayments) GetByMPPaymentID(context.Context, string) (*paymentstore.Payment, error) {
	if s.mpIDErr != nil {
		return nil, s.mpIDErr
	}
	if s.byMPID == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.byMPID, nil
}

func (s *stubPayments) GetByBookingID(context.Context, uuid.UUID) (*paymentstore.Payment, error) {
	if s.bookingErr != nil {
		return nil, s.bookingErr
	}
	if s.byBooking == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.byBooking, nil
}

// ListByBookingID returns the seeded ledger in insertion order. Tests that
// seed byBooking directly (never calling remember) get that single row back,
// matching what the real store would return for a booking with exactly one
// payment.
//
// bookingErr also fails this, the same way it fails GetByBookingID: existing
// tests use it to stand in for "the database would not answer" regardless of
// which of the two lookups a caller now makes, and the real ListByBookingID
// never returns ErrRecordNotFound for an empty ledger (nil, nil instead), so
// that one sentinel is translated rather than propagated.
func (s *stubPayments) ListByBookingID(_ context.Context, _ uuid.UUID) ([]*paymentstore.Payment, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	if s.bookingErr != nil {
		if errors.Is(s.bookingErr, data.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, s.bookingErr
	}
	if len(s.byBookingAll) > 0 {
		return s.byBookingAll, nil
	}
	if s.byBooking != nil {
		return []*paymentstore.Payment{s.byBooking}, nil
	}
	return nil, nil
}

func (s *stubPayments) InsertAndConfirmBooking(_ context.Context, p *paymentstore.Payment, b *bookingstore.Booking) error {
	if s.slotErr != nil && b.Status == "confirmed" {
		return s.slotErr
	}
	if s.insertErr != nil {
		return s.insertErr
	}
	// The real store fills the generated id in, and the claim that follows needs it.
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	s.inserted = p
	s.insertedRows = append(s.insertedRows, p)
	snapshot := *b
	s.insertedBooking = &snapshot
	s.remember(p)
	return nil
}

func (s *stubPayments) ConfirmWebhookPayment(_ context.Context, p *paymentstore.Payment, b *bookingstore.Booking) error {
	if s.slotErr != nil && b.Status == "confirmed" {
		return s.slotErr
	}
	if s.confirmErr != nil {
		return s.confirmErr
	}
	s.confirmed = p
	snapshot := *b
	s.confirmedBooking = &snapshot
	s.remember(p)
	return nil
}

// remember makes a written row readable again, which a stub that only records
// what it was handed never does.
//
// Both lookups matter and for different reasons. GetByMPPaymentID mirrors the
// payments table's partial unique index on mp_payment_id: the moment a row
// carries MercadoPago's payment id, the next lookup for that id finds it.
// GetByBookingID mirrors idx_payments_booking plus GetPaymentByBookingID's
// ordering: one booking's payment is readable back from the booking alone.
//
// Without both, every redelivery looks like a first delivery and a confirmation
// that is not idempotent — one that writes a second payment row for money that
// was captured once — ships green.
func (s *stubPayments) remember(p *paymentstore.Payment) {
	if p.MPPaymentID != nil && *p.MPPaymentID != "" {
		s.byMPID = p
	}
	s.byBooking = p
	s.byBookingAll = append(s.byBookingAll, p)
}

// RecordManualRefund is the method no rule in this module calls: it exists on
// PaymentStore so Service can proxy the payment ledger for the booking domain, and
// is recorded here so a test could see it if a rule ever did reach for it.
func (s *stubPayments) Insert(_ context.Context, p *paymentstore.Payment) error {
	if s.insertRowErr != nil {
		return s.insertRowErr
	}
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	s.insertedRows = append(s.insertedRows, p)
	s.remember(p)
	return nil
}

// ListByRegistrationID answers the ledger a test seeded for a registration.
func (s *stubPayments) ListByRegistrationID(_ context.Context, _ uuid.UUID) ([]*paymentstore.Payment, error) {
	return s.byRegistration, nil
}

// ConfirmRegistrationPayment is the real store's decision made by the test:
// regConfirmErr is what the capacity check under the event lock answered.
func (s *stubPayments) ConfirmRegistrationPayment(_ context.Context, p *paymentstore.Payment, _ uuid.UUID) error {
	if s.regConfirmErr != nil {
		return s.regConfirmErr
	}
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	s.regConfirmed = p
	s.remember(p)
	return nil
}

func (s *stubPayments) RecordManualRefund(_ context.Context, _ uuid.UUID) (int, error) {
	s.manualRefunds++
	return s.manualRefundAmount, nil
}

// RecordRejection is the store's conditional rejection write: like the real
// one it writes only onto a row that is still unpaid.
func (s *stubPayments) RecordRejection(_ context.Context, p *paymentstore.Payment) (bool, error) {
	if p.Status != "unpaid" {
		return false, nil
	}
	s.updated = p
	return true, nil
}

func (s *stubPayments) Update(_ context.Context, p *paymentstore.Payment) error {
	s.updated = p
	return nil
}

// UpdateUnlessRefundPending is Update, refused when claimedMeanwhile says a claim
// moved the row to refund_pending after the caller read it.
func (s *stubPayments) UpdateUnlessRefundPending(_ context.Context, p *paymentstore.Payment) (bool, error) {
	if s.claimedMeanwhile {
		return false, nil
	}
	s.updated = p
	return true, nil
}

// RecordWebhookRefund is ConfirmWebhookPayment, refused the same way.
func (s *stubPayments) RecordWebhookRefund(ctx context.Context, p *paymentstore.Payment, b *bookingstore.Booking) (bool, error) {
	if s.claimedMeanwhile {
		return false, nil
	}
	if err := s.ConfirmWebhookPayment(ctx, p, b); err != nil {
		return false, err
	}
	return true, nil
}

// InsertAndClaimRefund is one transaction in the real store, so a refused claim
// leaves no row behind here either.
func (s *stubPayments) InsertAndClaimRefund(ctx context.Context, p *paymentstore.Payment) (*paymentstore.RefundClaim, error) {
	if s.claimErr != nil {
		return nil, s.claimErr
	}
	if err := s.Insert(ctx, p); err != nil {
		return nil, err
	}
	return s.ClaimRefund(ctx, p.ID)
}

// InsertAndClaimRefundWithCause and ClaimRefundWithCause carry the cause onto
// the claim, as the real store does when it writes the attempt row.
func (s *stubPayments) InsertAndClaimRefundWithCause(ctx context.Context, p *paymentstore.Payment, cause paymentstore.RefundCause) (*paymentstore.RefundClaim, error) {
	claim, err := s.InsertAndClaimRefund(ctx, p)
	if claim != nil {
		claim.Cause = cause
	}
	return claim, err
}

func (s *stubPayments) ClaimRefundWithCause(ctx context.Context, paymentID uuid.UUID, cause paymentstore.RefundCause) (*paymentstore.RefundClaim, error) {
	claim, err := s.ClaimRefund(ctx, paymentID)
	if claim != nil {
		claim.Cause = cause
	}
	return claim, err
}

func (s *stubPayments) ClaimRefund(_ context.Context, paymentID uuid.UUID) (*paymentstore.RefundClaim, error) {
	if s.claimErr != nil {
		return nil, s.claimErr
	}
	if err := s.claimErrFor[paymentID]; err != nil {
		return nil, err
	}
	// The real claim is a committed row-level reservation, so a second claim on a
	// payment this stub already handed out has to be refused here too — otherwise
	// a caller that double-claims looks correct in tests.
	for _, claimed := range s.claimed {
		if claimed == paymentID {
			return nil, paymentstore.ErrRefundInFlight
		}
	}
	// The real claim refuses a row whose money is already back (claimable in
	// internal/payments/store/refunds.go): a claim against a refunded row is
	// what left a second payment on a cancelled booking captured.
	if p := s.paymentFor(paymentID); p != nil && (p.Status == "refunded" ||
		(p.Amount+p.ServiceFee > 0 && p.RefundAmount >= p.Amount+p.ServiceFee)) {
		return nil, paymentstore.ErrAlreadyRefunded
	}
	s.claimed = append(s.claimed, paymentID)
	if s.onClaim != nil {
		s.onClaim()
	}

	amount := s.claimAmount
	if amount == 0 {
		amount = 150_000
	}
	claim := &paymentstore.RefundClaim{
		AttemptID:      uuid.New(),
		PaymentID:      paymentID,
		MPPaymentID:    "mp-123",
		RefundCentavos: amount,
	}
	if p := s.paymentFor(paymentID); p != nil {
		claim.RegistrationID = p.RegistrationID
	}
	// The real ClaimRefund reads BookingID and ComplexID off the locked payment
	// row (internal/payments/store/refunds.go). Mirror that here so a caller building an
	// alert from claim.BookingID/ComplexID — the seller-credential refusal path
	// — sees the fixture's values, not the zero UUID.
	if p := s.paymentFor(paymentID); p != nil {
		claim.BookingID = p.BookingID
		claim.ComplexID = p.ComplexID
	}
	return claim, nil
}

// paymentFor returns whichever fixture payment matches id, mirroring how the
// real store would locate the row a claim is being made against.
func (s *stubPayments) paymentFor(id uuid.UUID) *paymentstore.Payment {
	if s.byBooking != nil && s.byBooking.ID == id {
		return s.byBooking
	}
	if s.byMPID != nil && s.byMPID.ID == id {
		return s.byMPID
	}
	for _, p := range s.byBookingAll {
		if p.ID == id {
			return p
		}
	}
	for _, p := range s.byRegistration {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// RecordRefundSuccess mirrors the real recorder's arithmetic, which is the
// whole point of it: internal/payments/store/refunds.go does not assign refund_amount, it
// *adds* the claim's figure to whatever the locked row already holds and caps
// the sum at amount + service_fee.
//
// Returning claim.RefundCentavos flat, as this stub used to, made the recorder
// look like an assignment — and an assignment cannot collide with the webhook
// path's own assignment. The collision is exactly the defect: two writers, two
// arithmetics, one column. A stub that cannot add cannot show a sum being
// counted twice.
func (s *stubPayments) RecordRefundSuccess(_ context.Context, claim paymentstore.RefundClaim, manualOwedCentavos int) (int, error) {
	if s.successErr != nil {
		return 0, s.successErr
	}
	s.recordedSuccess = append(s.recordedSuccess, claim)
	s.recordedSuccessManualOwed = append(s.recordedSuccessManualOwed, manualOwedCentavos)

	row := s.paymentFor(claim.PaymentID)
	if row == nil {
		// No fixture row to read back: the flat answer, as before.
		return claim.RefundCentavos, nil
	}
	totalPaid := row.Amount + row.ServiceFee
	refundTotal := min(row.RefundAmount+claim.RefundCentavos, totalPaid)
	row.RefundAmount = refundTotal
	if refundTotal >= totalPaid {
		row.Status = "refunded"
	} else {
		row.Status = "deposit_paid"
	}
	return refundTotal, nil
}

func (s *stubPayments) RecordRefundFailure(_ context.Context, claim paymentstore.RefundClaim, cause string) (bool, error) {
	if s.failureErr != nil {
		return false, s.failureErr
	}
	s.recordedFailure = append(s.recordedFailure, recordedFailure{claim: claim, cause: cause})
	return s.exhausted, nil
}

type stubBookings struct {
	booking *bookingstore.Booking
	err     error
	updated *bookingstore.Booking
	// markedOwed lists the bookings MarkManualBalanceOwed was called for.
	markedOwed []uuid.UUID
}

func (s *stubBookings) GetByID(context.Context, uuid.UUID) (*bookingstore.Booking, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.booking == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.booking, nil
}

func (s *stubBookings) Update(_ context.Context, b *bookingstore.Booking) error {
	s.updated = b
	return nil
}

func (s *stubBookings) MarkManualBalanceOwed(_ context.Context, b *bookingstore.Booking) error {
	s.markedOwed = append(s.markedOwed, b.ID)
	return nil
}

// stubLinkTokens stands in for the booking-link-token store's Mint method
// (LinkMinter). A stub that always succeeds is how a webhook confirmation
// that skips minting on failure would ship green, so mintErr lets a test
// reach that refusal.
type stubLinkTokens struct {
	mintErr error
	// failures is how many Mint calls fail with mintErr before the stub
	// recovers, for a transient failure a retry is meant to absorb. Zero means
	// every call fails once mintErr is set.
	failures int
	// calls counts every Mint call, failed or not.
	calls  int
	minted []uuid.UUID
}

func (s *stubLinkTokens) Mint(_ context.Context, bookingID uuid.UUID, _ time.Time) (string, error) {
	s.calls++
	if s.mintErr != nil && (s.failures == 0 || s.calls <= s.failures) {
		return "", s.mintErr
	}
	s.minted = append(s.minted, bookingID)
	return "stub-link-token-" + bookingID.String(), nil
}

type stubClients struct {
	client  *clientstore.Client
	err     error
	updated *clientstore.Client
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

func (s *stubClients) Update(_ context.Context, c *clientstore.Client) error {
	s.updated = c
	return nil
}

type stubComplexes struct {
	complex *complexstore.Complex
	err     error
	// calls counts GetByID invocations, so a test can assert the collector
	// check (the only caller of this method in internal/payments) runs
	// exactly once per webhook rather than once per branch it dominates.
	calls int
	// refreshedToken and refreshErr are what a renewal answers; staleTokens is
	// the token each renewal was asked to replace.
	refreshedToken string
	refreshErr     error
	staleTokens    []string
}

func (s *stubComplexes) RefreshMPCredentials(_ context.Context, _ uuid.UUID, stale string) (string, error) {
	s.staleTokens = append(s.staleTokens, stale)
	return s.refreshedToken, s.refreshErr
}

func (s *stubComplexes) GetByID(context.Context, uuid.UUID) (*complexstore.Complex, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	if s.complex == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.complex, nil
}

type stubCourts struct{ court *courtstore.Court }

func (s *stubCourts) GetByID(context.Context, uuid.UUID) (*courtstore.Court, error) {
	if s.court == nil {
		return nil, data.ErrRecordNotFound
	}
	return s.court, nil
}

// stubFailedRefunds is the queue side only: rows are now created and closed by the
// payment store's refund lifecycle, so this stub reads and claims, and both of
// those can fail.
type stubFailedRefunds struct {
	pending []*paymentstore.FailedRefund

	pendingErr    error
	processingErr error

	processing []uuid.UUID
}

func (s *stubFailedRefunds) GetPendingDue(context.Context) ([]*paymentstore.FailedRefund, error) {
	if s.pendingErr != nil {
		return nil, s.pendingErr
	}
	return s.pending, nil
}

func (s *stubFailedRefunds) MarkProcessing(_ context.Context, id uuid.UUID) error {
	if s.processingErr != nil {
		return s.processingErr
	}
	s.processing = append(s.processing, id)
	return nil
}

// callTrace records the order in which the stubs were used, so a test can assert
// that the event was recorded *before* any processing was attempted rather than
// only that both happened at some point.
type callTrace struct{ calls []string }

func (t *callTrace) add(name string) {
	if t != nil {
		t.calls = append(t.calls, name)
	}
}

// indexOf returns where name was first called, or -1 if it never was.
func (t *callTrace) indexOf(name string) int {
	for i, call := range t.calls {
		if call == name {
			return i
		}
	}
	return -1
}

// recordedWebhookFailure is one requeued event and the reason given for it.
type recordedWebhookFailure struct {
	id    uuid.UUID
	cause string
}

// stubWebhookEvents stands in for the durable inbox. Every step of it can be
// made to fail, because a store stub that always records successfully is exactly
// how a handler answering 200 without recording anything shipped green.
type stubWebhookEvents struct {
	trace *callTrace

	// insertErr fails the recording step, standing in for the database being
	// unavailable at the one moment the 200 depends on.
	insertErr error
	// claimRefused makes Claim report that another worker owns the row.
	claimRefused bool
	claimErr     error
	processedErr error
	failedErr    error
	// exhausted makes MarkFailed report the retry budget spent.
	exhausted bool

	pending    []*paymentstore.WebhookEvent
	pendingErr error

	inserted  []*paymentstore.WebhookEvent
	claimed   []uuid.UUID
	processed []uuid.UUID
	failed    []recordedWebhookFailure
}

func (s *stubWebhookEvents) Insert(_ context.Context, e *paymentstore.WebhookEvent) error {
	s.trace.add("record")
	if s.insertErr != nil {
		return s.insertErr
	}
	// The real store fills these in on the way back, and the worker needs the id.
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	e.Status = "pending"
	e.MaxRetries = 5
	s.inserted = append(s.inserted, e)
	return nil
}

func (s *stubWebhookEvents) GetPendingDue(context.Context) ([]*paymentstore.WebhookEvent, error) {
	if s.pendingErr != nil {
		return nil, s.pendingErr
	}
	return s.pending, nil
}

func (s *stubWebhookEvents) Claim(_ context.Context, id uuid.UUID) (bool, error) {
	if s.claimErr != nil {
		return false, s.claimErr
	}
	if s.claimRefused {
		return false, nil
	}
	s.claimed = append(s.claimed, id)
	return true, nil
}

func (s *stubWebhookEvents) MarkProcessed(_ context.Context, id uuid.UUID) error {
	if s.processedErr != nil {
		return s.processedErr
	}
	s.processed = append(s.processed, id)
	return nil
}

func (s *stubWebhookEvents) MarkFailed(_ context.Context, id uuid.UUID, cause string) (bool, error) {
	if s.failedErr != nil {
		return false, s.failedErr
	}
	s.failed = append(s.failed, recordedWebhookFailure{id: id, cause: cause})
	return s.exhausted, nil
}

// stubLocks grants the advisory lock unless told otherwise, so a test can
// simulate another instance already handling the same webhook.
// stubRefundIntents stands in for the reconciliation sweep's store layer.
type stubRefundIntents struct {
	orphans    []*bookingstore.Booking
	orphansErr error

	claimErr error
	// notFoundFor makes ClaimRefundIntent report ErrRecordNotFound for these
	// specific ids, standing in for another instance having already taken the
	// row.
	notFoundFor map[uuid.UUID]bool

	clearErr error
	// markErr refuses MarkRefundIntent, so a failed claim has nothing to stand
	// the marker up again with.
	markErr error
	// onMark runs when MarkRefundIntent succeeds.
	onMark func()

	claimed []uuid.UUID
	cleared []uuid.UUID
	marked  []uuid.UUID
	// causes is what SetRefundIntentCause stored, by booking.
	causes map[uuid.UUID]string
}

func (s *stubRefundIntents) MarkRefundIntent(_ context.Context, id uuid.UUID) error {
	if s.markErr != nil {
		return s.markErr
	}
	s.marked = append(s.marked, id)
	if s.onMark != nil {
		s.onMark()
	}
	return nil
}

func (s *stubRefundIntents) SetRefundIntentCause(_ context.Context, id uuid.UUID, cause string) error {
	if s.causes == nil {
		s.causes = map[uuid.UUID]string{}
	}
	s.causes[id] = cause
	return nil
}

func (s *stubRefundIntents) GetRefundIntentOrphans(context.Context, time.Duration, int) ([]*bookingstore.Booking, error) {
	if s.orphansErr != nil {
		return nil, s.orphansErr
	}
	return s.orphans, nil
}

func (s *stubRefundIntents) ClaimRefundIntent(_ context.Context, id uuid.UUID, _ time.Time) error {
	if s.claimErr != nil {
		return s.claimErr
	}
	if s.notFoundFor[id] {
		return data.ErrRecordNotFound
	}
	s.claimed = append(s.claimed, id)
	return nil
}

func (s *stubRefundIntents) ClearRefundIntent(_ context.Context, id uuid.UUID) error {
	if s.clearErr != nil {
		return s.clearErr
	}
	s.cleared = append(s.cleared, id)
	return nil
}

type stubLocks struct {
	trace    *callTrace
	taken    bool
	err      error
	attempts []string
	released int
}

func (s *stubLocks) TryAdvisory(_ context.Context, key string) (bool, func(), error) {
	s.trace.add("process")
	s.attempts = append(s.attempts, key)
	if s.err != nil {
		return false, func() {}, s.err
	}
	if s.taken {
		return false, func() {}, nil
	}
	return true, func() { s.released++ }, nil
}

type stubProvider struct {
	signatureErr error
	payment      *mp.Payment
	paymentErr   error
	// sellerPayment and sellerPaymentErr, when either is set, are what a
	// GetPayment made as a seller answers: MercadoPago shows the same payment
	// differently to the platform and to the account that collected it.
	sellerPayment    *mp.Payment
	sellerPaymentErr error
	refundErr        error
	// refundAmount is what MercadoPago answers an accepted refund with, in
	// pesos; zero answers with the amount asked for, as MercadoPago does.
	refundAmount float64
	// refundNoAmount and refundNoStatus make an accepted refund answer without
	// that field, as a 2xx whose body did not carry it decodes.
	refundNoAmount bool
	refundNoStatus bool
	// expired is a seller MercadoPago answers 401 to on every call.
	expired mp.Caller

	verified []string
	refunds  []float64
	// refundKeys is the idempotency key each RefundPayment call carried, in order.
	refundKeys []string
	// callers is who each provider call was made as, in order. mp.Caller is
	// comparable, so a test says which party it expected by building the same
	// one — mp.AsPlatform() or mustSeller — rather than by matching a token
	// string the stub would have had to be handed in the clear.
	callers []mp.Caller
}

// mustSeller is mp.AsSeller for the tokens a test hard-codes and knows are
// non-empty, so a fixture never quietly builds the unnamed caller the provider
// refuses.
func mustSeller(t *testing.T, token string) mp.Caller {
	t.Helper()
	caller, err := mp.AsSeller(token)
	if err != nil {
		t.Fatalf("mp.AsSeller(%q): %v", token, err)
	}
	return caller
}

func (s *stubProvider) VerifyWebhookSignature(_ *http.Request, dataID string) error {
	s.verified = append(s.verified, dataID)
	return s.signatureErr
}

func (s *stubProvider) GetPayment(_ context.Context, _ string, caller mp.Caller) (*mp.Payment, error) {
	s.callers = append(s.callers, caller)
	if s.expired != (mp.Caller{}) && caller == s.expired {
		return nil, &mp.APIError{StatusCode: http.StatusUnauthorized, Body: "invalid_token"}
	}
	if caller != mp.AsPlatform() && (s.sellerPayment != nil || s.sellerPaymentErr != nil) {
		return s.sellerPayment, s.sellerPaymentErr
	}
	if s.paymentErr != nil {
		return nil, s.paymentErr
	}
	if s.payment == nil {
		// The real client never returns a nil payment with a nil error, so
		// neither does this.
		return &mp.Payment{ID: 123, Status: "pending"}, nil
	}
	return s.payment, nil
}

func (s *stubProvider) RefundPayment(_ context.Context, _ string, amount float64, idempotencyKey string, caller mp.Caller) (*mp.Refund, error) {
	s.callers = append(s.callers, caller)
	s.refundKeys = append(s.refundKeys, idempotencyKey)
	if s.expired != (mp.Caller{}) && caller == s.expired {
		return nil, &mp.APIError{StatusCode: http.StatusUnauthorized, Body: "invalid_token"}
	}
	if s.refundErr != nil {
		return nil, s.refundErr
	}
	s.refunds = append(s.refunds, amount)
	refund := &mp.Refund{Amount: amount, Status: "approved"}
	if s.refundAmount != 0 {
		refund.Amount = s.refundAmount
	}
	if s.refundNoAmount {
		refund.Amount = 0
	}
	if s.refundNoStatus {
		refund.Status = ""
	}
	return refund, nil
}

type stubNotifier struct {
	confirmations []notifications.BookingConfirmation
	refunds       []notifications.Refund
	ownerRefunds  []notifications.OwnerBookingRefund
	// ownerDuplicates and owedByVenue are the duplicate-payment and the
	// owed-by-hand notices, in order.
	ownerDuplicates []notifications.OwnerDuplicatePaymentRefund
	owedByVenue     []notifications.RefundOwed
	// confirmErr is what BookingConfirmed returns, as when the queue refuses
	// the client's confirmation.
	confirmErr error
}

func (s *stubNotifier) BookingConfirmed(c notifications.BookingConfirmation) error {
	s.confirmations = append(s.confirmations, c)
	return s.confirmErr
}

func (s *stubNotifier) DepositRefunded(r notifications.Refund) error {
	s.refunds = append(s.refunds, r)
	return nil
}

func (s *stubNotifier) OwnerBookingRefunded(r notifications.OwnerBookingRefund) {
	s.ownerRefunds = append(s.ownerRefunds, r)
}

func (s *stubNotifier) OwnerDuplicatePaymentRefunded(r notifications.OwnerDuplicatePaymentRefund) {
	s.ownerDuplicates = append(s.ownerDuplicates, r)
}

func (s *stubNotifier) RefundOwedByVenue(r notifications.RefundOwed) {
	s.owedByVenue = append(s.owedByVenue, r)
}

// stubWaitlist keeps every freed slot the waitlist is handed.
type stubWaitlist struct{ freed []waitlist.Freed }

func (s *stubWaitlist) SlotFreed(_ context.Context, freed waitlist.Freed) {
	s.freed = append(s.freed, freed)
}

// stubRecorder keeps every audit entry it is handed, whole.
//
// A stub that counted calls would pass for a handler that writes an empty
// entry, which is the failure mode this repository has already shipped behind
// doubles that could not observe. The tests below assert on the action, the
// entity, the complex the entry is scoped to and the encoded value.
type stubRecorder struct{ entries []audit.Entry }

func (s *stubRecorder) Record(e audit.Entry) { s.entries = append(s.entries, e) }

// find returns the entries recorded under one action, in order.
func (s *stubRecorder) find(action string) []audit.Entry {
	var found []audit.Entry
	for _, e := range s.entries {
		if e.Action == action {
			found = append(found, e)
		}
	}
	return found
}

// value re-encodes an entry's NewValue the way audit.Recorder.Record does and
// decodes it back into a map, so a test asserts on the JSON that would reach
// the audit_log row rather than on the struct the handler happened to build.
func value(t *testing.T, e audit.Entry) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(e.NewValue)
	if err != nil {
		t.Fatalf("audit value does not encode: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("audit value is not a JSON object: %v", err)
	}
	return decoded
}

type stubBroadcaster struct{ published []uuid.UUID }

func (s *stubBroadcaster) PublishBookingChanged(complexID uuid.UUID) {
	s.published = append(s.published, complexID)
}

type fixture struct {
	handler       *Handler
	service       *Service
	payments      *stubPayments
	bookings      *stubBookings
	clients       *stubClients
	complexes     *stubComplexes
	courts        *stubCourts
	failedRefunds *stubFailedRefunds
	webhookEvents *stubWebhookEvents
	refundIntents *stubRefundIntents
	linkTokens    *stubLinkTokens
	locks         *stubLocks
	provider      *stubProvider
	notify        *stubNotifier
	waitlist      *stubWaitlist
	realtime      *stubBroadcaster
	audit         *stubRecorder
	trace         *callTrace
	logs          *bytes.Buffer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	logs := &bytes.Buffer{}
	trace := &callTrace{}
	f := &fixture{
		payments:      &stubPayments{},
		bookings:      &stubBookings{},
		clients:       &stubClients{},
		complexes:     &stubComplexes{},
		courts:        &stubCourts{},
		failedRefunds: &stubFailedRefunds{},
		webhookEvents: &stubWebhookEvents{trace: trace},
		refundIntents: &stubRefundIntents{},
		linkTokens:    &stubLinkTokens{},
		locks:         &stubLocks{trace: trace},
		provider:      &stubProvider{},
		notify:        &stubNotifier{},
		waitlist:      &stubWaitlist{},
		realtime:      &stubBroadcaster{},
		audit:         &stubRecorder{},
		trace:         trace,
		logs:          logs,
	}
	// The production log bridge, so a test that binds a Sentry client sees
	// every event a failure produces: the alert and any bridged log line.
	logger := slog.New(sentryx.NewHandler(slog.NewTextHandler(logs, nil), sentry.CurrentHub()))
	f.service = NewService(Dependencies{
		Payments:      f.payments,
		Bookings:      f.bookings,
		Clients:       f.clients,
		Complexes:     f.complexes,
		Courts:        f.courts,
		FailedRefunds: f.failedRefunds,
		WebhookEvents: f.webhookEvents,
		RefundIntents: f.refundIntents,
		LinkTokens:    f.linkTokens,
		Locks:         f.locks,
		Provider:      f.provider,
		Notify:        f.notify,
		Waitlist:      f.waitlist,
		Realtime:      f.realtime,
		Audit:         f.audit,
		Logger:        logger,
		Run:           func(fn func()) { fn() }, // inline, so tests observe the work
	}, Config{PublicURL: "https://vibe.test", CancellationGracePeriod: 15 * time.Minute, LinkTokenBuffer: 24 * time.Hour})
	f.handler = NewHandler(f.service, f.provider, httpx.NewResponder(logger), logger)
	return f
}

// paidBooking returns a confirmed, deposit-paid booking and its payment.
func paidBooking(complexID uuid.UUID) (*bookingstore.Booking, *paymentstore.Payment) {
	bookingID := uuid.New()
	mpID := "mp-123"
	return &bookingstore.Booking{
		ID: bookingID, ComplexID: complexID, ClientID: uuid.New(), CourtID: uuid.New(),
		Status: "confirmed", CollectionStatus: bookingstore.CollectionStatusDepositPaid,
		RefundStatus: bookingstore.RefundStatusNone, Price: 500_000,
		Date: time.Now().AddDate(0, 0, 7), StartTime: "18:00", DurationMinutes: 90,
		CreatedAt: time.Now(),
	}, &paymentstore.Payment{
		ID: uuid.New(), BookingID: bookingID, ComplexID: complexID, Amount: 150_000,
		Status: "deposit_paid", MPPaymentID: &mpID,
	}
}

// sellerTestToken is the placeholder seller access token every fixture below
// uses when a test needs sellerCredential to succeed rather than exercise one
// of its three refusal arms.
const sellerTestToken = "seller-access-token"

// linkedComplex returns a complex whose stored MercadoPago credential reads
// (SellerAccessToken) as well as whose MPUserID (the collector check) are
// both set — the ordinary state of a complex that has connected MercadoPago.
// mpUserID may be "" for a test that does not exercise the collector check.
//
// Building this through complexstore.NewComplexForTest is required: the credential
// fields are unexported, so a bare &complexstore.Complex{} literal outside
// internal/data can never carry a seller token, and sellerCredential would
// then always refuse with ErrMPNotConnected regardless of what the test is
// actually about.
func linkedComplex(id uuid.UUID, mpUserID string) *complexstore.Complex {
	token := sellerTestToken
	c := complexstore.NewComplexForTest(id, &token, nil)
	if mpUserID != "" {
		c.MPUserID = &mpUserID
	}
	return c
}

var (
	errProvider = errors.New("mercadopago unavailable")
	errDatabase = errors.New("database unavailable")
	errRecord   = errors.New("recording the refund failed")
)

// pendingBooking returns a booking still waiting on payment together with the
// MercadoPago payment that pays for it exactly, so a test exercising the confirmation
// path clears the amount check and is decided by whatever it is actually testing.
func pendingBooking(complexID uuid.UUID) (*bookingstore.Booking, *mp.Payment) {
	booking := &bookingstore.Booking{
		ID: uuid.New(), ComplexID: complexID, ClientID: uuid.New(), CourtID: uuid.New(),
		Status: "pending", CollectionStatus: bookingstore.CollectionStatusUnpaid,
		RefundStatus: bookingstore.RefundStatusNone, Price: 500_000, DepositAmount: 150_000,
		Date: time.Now().AddDate(0, 0, 7), StartTime: "18:00", DurationMinutes: 90,
		CreatedAt: time.Now(),
	}
	totalCentavos := booking.DepositAmount + pricing.ServiceFee(booking.DepositAmount)
	return booking, &mp.Payment{
		ID:                123,
		Status:            "approved",
		TransactionAmount: float64(totalCentavos) / 100.0,
	}
}
