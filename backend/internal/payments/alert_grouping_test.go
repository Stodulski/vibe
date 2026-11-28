package payments

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	bookingstore "github.com/stodulski/vibe-server/internal/bookings/store"
	clientstore "github.com/stodulski/vibe-server/internal/clients/store"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
)

// The money alerts went out at info level with the booking id in the message,
// so Sentry opened one issue per booking and an operator could not tell how
// often the same failure was happening. An alert is now one error-level issue
// per kind of failure, and the ids travel as data on each event.
func TestAMoneyAlertIsAnErrorGroupedByKindNotByBooking(t *testing.T) {
	sentryEvents := withCapturedSentryEvents(t)
	var bookingIDs []uuid.UUID

	for range 2 {
		f := newFixture(t)
		complexID, bookingID := uuid.New(), uuid.New()
		bookingIDs = append(bookingIDs, bookingID)
		booking := &bookingstore.Booking{
			ID: bookingID, ComplexID: complexID, ClientID: uuid.New(), CourtID: uuid.New(),
			Status: "cancelled", CollectionStatus: bookingstore.CollectionStatusDepositPaid,
			RefundStatus: bookingstore.RefundStatusNone, Price: 1_500_000, DepositAmount: 1_000_000,
		}
		f.payments.byBookingAll = []*paymentstore.Payment{{
			ID: uuid.New(), BookingID: bookingID, ComplexID: complexID,
			Amount: 1_000_000, Status: "deposit_paid", Method: "cash",
		}}
		f.complexes.complex = linkedComplex(complexID, "")
		f.clients.client = &clientstore.Client{ID: booking.ClientID, FirstName: "Ana"}

		f.service.AutoRefundIfPaid(t.Context(), booking)
	}

	owed := sentryEvents.titled("MANUAL REFUND OWED")
	if len(owed) != 2 {
		t.Fatalf("want one MANUAL REFUND OWED event per booking; got %d in %q", len(owed), sentryEvents.messages())
	}
	for i, ev := range owed {
		if ev.Level != "error" {
			t.Errorf("level = %q, want error: money owed by hand is an incident", ev.Level)
		}
		if strings.Contains(ev.Message, bookingIDs[i].String()) {
			t.Errorf("message %q carries the booking id; that splits the issue per booking", ev.Message)
		}
		if got := ev.Contexts["log"]["booking_id"]; got != bookingIDs[i].String() {
			t.Errorf("log context booking_id = %v, want %s", got, bookingIDs[i])
		}
	}
	if !slices.Equal(owed[0].Fingerprint, owed[1].Fingerprint) || len(owed[0].Fingerprint) == 0 {
		t.Errorf("fingerprints %v and %v must match: two bookings are one kind of failure",
			owed[0].Fingerprint, owed[1].Fingerprint)
	}
}
