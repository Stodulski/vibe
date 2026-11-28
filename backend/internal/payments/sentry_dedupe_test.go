package payments

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	bookingstore "github.com/stodulski/vibe-server/internal/bookings/store"
	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	complexstore "github.com/stodulski/vibe-server/internal/complexes/store"
	"github.com/stodulski/vibe-server/internal/mp"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
	"github.com/stodulski/vibe-server/internal/platform/sentryx"
)

// One failure is one event per stage a person has to act on. An alerted
// webhook failure is returned to the dispatcher, which logs it again on every
// retry; those lines are not new events.
func TestAnAlertedWebhookFailureIsNotSentAgainOnEachRetry(t *testing.T) {
	sentryEvents := withCapturedSentryEvents(t)
	f := newFixture(t)
	complexID := uuid.New()
	booking, deposit := paidBooking(complexID)
	booking.Status = bookingstore.BookingStatusConfirmed
	recorded := "mp-OLD"
	deposit.MPPaymentID = &recorded
	f.payments.byBooking = deposit
	f.payments.byBookingAll = []*paymentstore.Payment{deposit}
	f.payments.insertRowErr = errDatabase
	f.complexes.complex = linkedComplex(complexID, "111111111")
	f.bookings.booking = booking
	f.provider.payment = &mp.Payment{
		ID: 123, Status: "approved", TransactionAmount: 1500,
		CollectorID: 111111111, ExternalReference: booking.ID.String(),
	}

	err := f.service.processPaymentWebhook(t.Context(), "mp-123")
	if err == nil {
		t.Fatal("the event must fail so it is retried")
	}
	for range 3 {
		f.service.requeueWebhookEvent(t.Context(),
			&paymentstore.WebhookEvent{ID: uuid.New(), EventType: "payment", ExternalID: "mp-123"}, err)
	}

	if got := sentryEvents.messages(); len(got) != 1 || !strings.HasPrefix(got[0], "SETTLED BOOKING PAID AGAIN NOT RECORDED") {
		t.Fatalf("want the alert alone; captured %q", got)
	}
}

// A credential refusal alerts SELLER CREDENTIAL; the refund's own "rejected,
// queued for retry" line for the same refusal is not a second event.
func TestACredentialRefusalIsOneEvent(t *testing.T) {
	f := newFixture(t)
	complexID := uuid.New()
	booking, payment := paidBooking(complexID)
	f.payments.byBooking = payment
	f.complexes.complex = complexstore.NewComplexWithUnreadableCredentialForTest(complexID)
	f.clients.client = &clientstore.Client{ID: booking.ClientID}
	sentryEvents := withCapturedSentryEvents(t)

	f.service.AutoRefundIfPaid(t.Context(), booking)

	for _, m := range sentryEvents.messages() {
		if strings.Contains(m, "rejected the refund") {
			t.Errorf("the refusal was already alerted; captured a second event %q", m)
		}
	}
	if _, found := findMessage(sentryEvents.messages(), "SELLER CREDENTIAL"); !found {
		t.Fatalf("the alert itself must still go out; captured %q", sentryEvents.messages())
	}
}

type failingBody struct{}

func (failingBody) Read([]byte) (int, error) { return 0, errors.New("connection reset by peer") }

// A body that cannot be read is answered 500 so MercadoPago redelivers: one
// event for it, not the log line plus the 500.
func TestAnUnreadableWebhookBodyIsOneEvent(t *testing.T) {
	sentryEvents := withCapturedSentryEvents(t)
	f := newFixture(t)
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/webhooks/mercadopago", failingBody{})
	r = sentryx.WithRequestScope(r, "req-body")

	w := httptest.NewRecorder()
	f.handler.MercadoPagoWebhook(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	if got := sentryEvents.messages(); len(got) != 1 {
		t.Fatalf("want one event for the failed read; captured %q", got)
	}
}

// Anyone can post to the webhook. An oversized body is dropped without an
// event, and rejected signatures send one event per window (a wrong secret is
// an outage worth seeing) rather than one per request.
func TestWebhookAbuseDoesNotFloodSentry(t *testing.T) {
	sentryEvents := withCapturedSentryEvents(t)
	f := newFixture(t)
	f.provider.signatureErr = errors.New("signature mismatch")

	for range 3 {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
			"/api/v1/webhooks/mercadopago?data.id=1&type=payment", strings.NewReader(`{"type":"payment","data":{"id":"1"}}`))
		f.handler.MercadoPagoWebhook(httptest.NewRecorder(), sentryx.WithRequestScope(r, "req-sig"))
	}
	big := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/webhooks/mercadopago",
		strings.NewReader(strings.Repeat("x", webhookBodyLimit+10)))
	f.handler.MercadoPagoWebhook(httptest.NewRecorder(), sentryx.WithRequestScope(big, "req-big"))

	if got := sentryEvents.messages(); len(got) != 1 {
		t.Fatalf("want one event for the rejected signatures and none for the oversized body; captured %q", got)
	}
}
