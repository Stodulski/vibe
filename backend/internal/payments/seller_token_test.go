package payments

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	courtstore "github.com/stodulski/vibe-server/internal/courts/store"
	"github.com/stodulski/vibe-server/internal/mp"
	"github.com/stodulski/vibe-server/internal/mpcred"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
)

const renewedTestToken = "renewed-access-token"

// expireSellerToken has MercadoPago answer 401 to the venue's stored token, and
// a renewal hand out a new one.
func (f *fixture) expireSellerToken(t *testing.T) {
	t.Helper()
	f.provider.expired = mustSeller(t, sellerTestToken)
	f.complexes.refreshedToken = renewedTestToken
}

// queueRefund queues one refund attempt of 500 pesos on MercadoPago payment 123.
func (f *fixture) queueRefund(complexID uuid.UUID) *paymentstore.FailedRefund {
	mpID, bookingID := "123", uuid.New()
	row := &paymentstore.Payment{ID: uuid.New(), BookingID: bookingID, ComplexID: complexID, Amount: 50_000, Status: "refund_pending", MPPaymentID: &mpID}
	f.payments.byBookingAll = []*paymentstore.Payment{row}
	attempt := &paymentstore.FailedRefund{ID: uuid.New(), PaymentID: row.ID, BookingID: bookingID, ComplexID: complexID, Amount: 50_000, MPPaymentID: mpID}
	f.failedRefunds.pending = []*paymentstore.FailedRefund{attempt}
	return attempt
}

// A venue's access token expires every 180 days. A refund that met the expired
// one was queued as if MercadoPago had refused it, and spent its retries on the
// same dead token.
func TestARefundThatMeetsAnExpiredTokenRenewsItAndIsMade(t *testing.T) {
	for name, refreshErr := range map[string]error{
		"renewed":                        nil,
		"renewed but the write was lost": fmt.Errorf("%w: db down", mpcred.ErrMPRefreshNotPersisted),
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			complexID := uuid.New()
			booking, payment := paidBooking(complexID)
			booking.Status = "cancelled"
			f.payments.byBooking = payment
			f.complexes.complex = linkedComplex(complexID, "")
			f.clients.client = &clientstore.Client{ID: booking.ClientID}
			f.expireSellerToken(t)
			f.complexes.refreshErr = refreshErr
			withCapturedSentryEvents(t)

			outcome := f.service.AutoRefundIfPaid(t.Context(), booking)

			if outcome.Result != paymentstore.RefundIssued || len(f.payments.recordedSuccess) != 1 || len(f.payments.recordedFailure) != 0 {
				t.Fatalf("the refund must be made and recorded; outcome %+v, successes %d, failures %+v",
					outcome, len(f.payments.recordedSuccess), f.payments.recordedFailure)
			}
			if want := []mp.Caller{mustSeller(t, sellerTestToken), mustSeller(t, renewedTestToken)}; !slices.Equal(f.provider.callers, want) {
				t.Errorf("MercadoPago must be asked with the stored token and then the renewed one; got %d calls", len(f.provider.callers))
			}
			if !slices.Equal(f.complexes.staleTokens, []string{sellerTestToken}) {
				t.Errorf("one renewal, naming the refused token; got %v", f.complexes.staleTokens)
			}
			if keys := f.provider.refundKeys; len(keys) != 2 || keys[0] == "" || keys[0] != keys[1] {
				t.Errorf("both tries are one refund and must share its key; got %v", keys)
			}
		})
	}
}

// The read that keeps a refund from being made twice has to work on the renewed
// token too: renewing only for the refund would skip it exactly when it matters.
func TestARetryRenewsTheTokenBeforeReadingWhetherTheRefundWasMade(t *testing.T) {
	for _, alreadyRefunded := range []bool{true, false} {
		t.Run(fmt.Sprintf("already refunded %v", alreadyRefunded), func(t *testing.T) {
			f := newFixture(t)
			complexID := uuid.New()
			f.complexes.complex = linkedComplex(complexID, "")
			f.queueRefund(complexID)
			f.expireSellerToken(t)
			f.provider.sellerPayment = &mp.Payment{ID: 123, Status: "approved", TransactionAmount: 2_000}
			wantRefunds := 1
			if alreadyRefunded {
				f.provider.sellerPayment.TransactionAmountRefunded = 500
				wantRefunds = 0
			}
			withCapturedSentryEvents(t)

			f.service.RetryFailedRefunds(t.Context())

			if len(f.provider.refundKeys) != wantRefunds {
				t.Errorf("refund calls = %d, want %d", len(f.provider.refundKeys), wantRefunds)
			}
			if len(f.payments.recordedSuccess) != 1 {
				t.Errorf("the attempt must be settled; got %+v, failures %+v", f.payments.recordedSuccess, f.payments.recordedFailure)
			}
			if len(f.complexes.staleTokens) != 1 {
				t.Errorf("one attempt must renew the token once; got %d", len(f.complexes.staleTokens))
			}
		})
	}
}

// Only the venue can bring back a connection MercadoPago dropped. The attempt is
// queued under its own reason, spends a retry, and no refund is sent.
func TestARetryOfAVenueMercadoPagoDroppedStopsAtTheRefusal(t *testing.T) {
	f := newFixture(t)
	complexID := uuid.New()
	f.complexes.complex = linkedComplex(complexID, "")
	f.queueRefund(complexID)
	f.expireSellerToken(t)
	f.complexes.refreshedToken = ""
	f.complexes.refreshErr = fmt.Errorf("%w: %w", mpcred.ErrMPReconnectRequired, &mp.APIError{StatusCode: http.StatusBadRequest, Body: `{"error":"invalid_grant"}`})
	sentryEvents := withCapturedSentryEvents(t)

	f.service.RetryFailedRefunds(t.Context())

	if len(f.provider.callers) != 1 || len(f.provider.refundKeys) != 0 {
		t.Errorf("nothing may be asked of MercadoPago after the refusal; calls %d, refunds %v", len(f.provider.callers), f.provider.refundKeys)
	}
	if len(f.payments.recordedFailure) != 1 {
		t.Fatalf("the refusal must be recorded once; got %+v", f.payments.recordedFailure)
	}
	if cause := f.payments.recordedFailure[0].cause; !strings.Contains(cause, "seller connection ended") || strings.Contains(cause, "unavailable") {
		t.Errorf("the cause must name the ended connection and not read as an outage; got %q", cause)
	}
	if _, found := findMessage(sentryEvents.messages(), "SELLER CREDENTIAL RECONNECT REQUIRED"); !found {
		t.Errorf("the refusal must alert under its own reason; captured %q", sentryEvents.messages())
	}
}

// A renewal that fails for any other reason says nothing about the refund, so
// the attempt carries the marker that does not spend a retry. The retry job
// meets the failure on its read, whose error is only logged, and must not lose
// the reason there.
func TestARefundWhoseTokenCouldNotBeRenewedDoesNotSpendARetry(t *testing.T) {
	for name, work := range map[string]func(*testing.T, *fixture, uuid.UUID){
		"first attempt": func(t *testing.T, f *fixture, complexID uuid.UUID) {
			booking, payment := paidBooking(complexID)
			booking.Status = "cancelled"
			f.payments.byBooking = payment
			f.clients.client = &clientstore.Client{ID: booking.ClientID}
			f.service.AutoRefundIfPaid(t.Context(), booking)
		},
		"retry job": func(t *testing.T, f *fixture, complexID uuid.UUID) {
			f.queueRefund(complexID)
			f.service.RetryFailedRefunds(t.Context())
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			complexID := uuid.New()
			f.complexes.complex = linkedComplex(complexID, "")
			f.expireSellerToken(t)
			f.complexes.refreshedToken = ""
			f.complexes.refreshErr = errors.New("another refresh is still running")
			withCapturedSentryEvents(t)

			work(t, f, complexID)

			if len(f.payments.recordedFailure) != 1 || len(f.payments.recordedSuccess) != 0 {
				t.Fatalf("the refund must stay queued; failures %+v, successes %+v", f.payments.recordedFailure, f.payments.recordedSuccess)
			}
			if cause := f.payments.recordedFailure[0].cause; !strings.Contains(cause, "seller credential unavailable") {
				t.Errorf("the cause must carry the outage marker; got %q", cause)
			}
			if len(f.complexes.staleTokens) != 1 || len(f.provider.callers) != 1 {
				t.Errorf("one renewal and no call after it failed; renewals %d, calls %d", len(f.complexes.staleTokens), len(f.provider.callers))
			}
		})
	}
}

// The webhook's reads as the seller renew the token too. When MercadoPago
// dropped the connection the event is retried, whatever status the refusal
// carried: a 403 from the token endpoint is not the payment's 403, which would
// refuse a genuine payment for good.
func TestTheCollectorReadRenewsAnExpiredToken(t *testing.T) {
	tests := []struct {
		name        string
		refreshErr  error
		wantConfirm bool
	}{
		{name: "renewed", wantConfirm: true},
		{
			name:       "MercadoPago dropped the connection",
			refreshErr: fmt.Errorf("%w: %w", mpcred.ErrMPReconnectRequired, &mp.APIError{StatusCode: http.StatusForbidden, Body: `{"error":"invalid_grant"}`}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			complexID := uuid.New()
			booking, mpPayment := pendingBooking(complexID)
			mpPayment.CollectorID = 0
			f.bookings.booking = booking
			f.clients.client = &clientstore.Client{ID: booking.ClientID, FirstName: "Ana", LastName: "Diaz"}
			f.courts.court = &courtstore.Court{ID: booking.CourtID, Name: "Court 1"}
			f.complexes.complex = linkedComplex(complexID, "111111111")
			f.expireSellerToken(t)
			f.complexes.refreshErr = tt.refreshErr
			f.provider.sellerPayment = &mp.Payment{ID: 123, Status: "approved", CollectorID: 111111111}
			withCapturedSentryEvents(t)

			err := f.service.processApprovedPayment(t.Context(), booking, mpPayment, "123")

			if confirmed := booking.Status == "confirmed"; confirmed != tt.wantConfirm {
				t.Errorf("confirmed = %v, want %v", confirmed, tt.wantConfirm)
			}
			if retried := err != nil; retried == tt.wantConfirm {
				t.Errorf("retried = %v (err %v), want %v", retried, err, !tt.wantConfirm)
			}
		})
	}
}

func TestTheRefundedTotalReadRenewsAnExpiredToken(t *testing.T) {
	f := newFixture(t)
	complexID := uuid.New()
	f.complexes.complex = linkedComplex(complexID, "")
	f.expireSellerToken(t)
	f.provider.sellerPayment = &mp.Payment{ID: 123, TransactionAmountRefunded: 500}
	payment := &mp.Payment{ID: 123, Status: "refunded"}

	if err := f.service.readRefundedTotalAsSeller(t.Context(), complexID, payment, "123"); err != nil {
		t.Fatalf("readRefundedTotalAsSeller: %v", err)
	}
	if payment.TransactionAmountRefunded != 500 {
		t.Errorf("refunded total = %v, want the seller's 500", payment.TransactionAmountRefunded)
	}
}
