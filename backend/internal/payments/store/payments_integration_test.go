//go:build integration

package store_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
)

// A booking can legitimately carry more than one payment row — the MercadoPago checkout
// row and a cash row added at the desk — and the index on payments(booking_id) is not
// unique, so an unordered lookup returns whichever row the scan reaches first. The
// refund path needs the row carrying mp_payment_id: pick the cash row and the refund has
// nothing to send to the provider. Both insertion orders are exercised because the
// defect was precisely that the answer depended on them.
func TestGetPaymentByBookingIDPrefersTheMercadoPagoRow(t *testing.T) {
	tests := []struct {
		name      string
		cashFirst bool
	}{
		{name: "the cash row was inserted first", cashFirst: true},
		{name: "the MercadoPago row was inserted first", cashFirst: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := datatest.Isolated(t)
			ctx := context.Background()

			booking := f.CreateBooking(t, datatest.BookingOptions{})
			mpPaymentID := "mp-" + uuid.NewString()

			var mpPayment, cashPayment *paymentstore.Payment
			if tt.cashFirst {
				cashPayment = f.CreatePayment(t, booking.ID, 150_000, 0, nil)
				mpPayment = f.CreatePayment(t, booking.ID, 150_000, 7_500, &mpPaymentID)
			} else {
				mpPayment = f.CreatePayment(t, booking.ID, 150_000, 7_500, &mpPaymentID)
				cashPayment = f.CreatePayment(t, booking.ID, 150_000, 0, nil)
			}

			found, err := f.Stores.Payments.GetByBookingID(ctx, booking.ID)
			if err != nil {
				t.Fatalf("GetByBookingID: %v", err)
			}

			if found.ID == cashPayment.ID {
				t.Fatal("the lookup returned the cash row, which carries no MercadoPago id to refund against")
			}
			if found.ID != mpPayment.ID {
				t.Fatalf("want the MercadoPago payment %s; got %s", mpPayment.ID, found.ID)
			}
			if found.MPPaymentID == nil || *found.MPPaymentID != mpPaymentID {
				t.Errorf("want mp_payment_id %q; got %v", mpPaymentID, found.MPPaymentID)
			}
		})
	}
}

// ListByBookingID is the whole-ledger counterpart to GetByBookingID: callers
// that sum money across every payment row (the refund path) or show every
// payment on a booking (the detail endpoint) cannot use a query that silently
// picks one row and discards the rest.
func TestListPaymentsByBookingIDReturnsEveryRowOldestFirst(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := context.Background()

	booking := f.CreateBooking(t, datatest.BookingOptions{})
	mpPaymentID := "mp-" + uuid.NewString()

	cashPayment := f.CreatePayment(t, booking.ID, 150_000, 0, nil)
	mpPayment := f.CreatePayment(t, booking.ID, 150_000, 7_500, &mpPaymentID)

	found, err := f.Stores.Payments.ListByBookingID(ctx, booking.ID)
	if err != nil {
		t.Fatalf("ListByBookingID: %v", err)
	}

	if len(found) != 2 {
		t.Fatalf("want 2 payments; got %d", len(found))
	}
	if found[0].ID != cashPayment.ID {
		t.Errorf("want the cash payment %s first (created first); got %s", cashPayment.ID, found[0].ID)
	}
	if found[1].ID != mpPayment.ID {
		t.Errorf("want the MercadoPago payment %s second (created second); got %s", mpPayment.ID, found[1].ID)
	}
}

// GetPaymentByMPID has no ORDER BY and no LIMIT, and it is a sqlc `:one` query —
// which means pgx takes the first row the scan reaches and silently discards the
// rest. That is only safe because the result set can never hold more than one
// row, and this is the test that says so out loud: the partial
// unique index on payments(mp_payment_id) WHERE mp_payment_id IS NOT NULL is
// what makes the lookup deterministic.
//
// It matters because that lookup is the webhook's idempotency gate. If two rows
// could ever carry the same MercadoPago payment id, a redelivery would be
// answered by whichever row Postgres happened to reach first, and the refund
// path would compute what to send back from a row that may not be the one the
// money is on.
//
// The guarantee lives in the schema rather than in the query, so it is the
// schema that has to be pinned. Drop that index and the query becomes
// non-deterministic without a single line of Go changing.
func TestOneMercadoPagoPaymentIDCannotBeOnTwoPaymentRows(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := context.Background()

	booking := f.CreateBooking(t, datatest.BookingOptions{})
	mpPaymentID := "mp-" + uuid.NewString()

	recorded := f.CreatePayment(t, booking.ID, 150_000, 7_500, &mpPaymentID)

	// A booking may legitimately carry more than one payment row, so the index on
	// payments(booking_id) does not stop this. The second row is what a redelivery
	// that re-inserted instead of reusing the first would produce, and only the
	// unique index on mp_payment_id refuses it.
	duplicate := &paymentstore.Payment{
		BookingID:   booking.ID,
		ComplexID:   f.ComplexID,
		Amount:      150_000,
		ServiceFee:  7_500,
		Method:      "mercadopago",
		Status:      "deposit_paid",
		MPPaymentID: &mpPaymentID,
	}
	if err := f.Stores.Payments.Insert(f.Scoped(ctx), duplicate); err == nil {
		t.Fatal("the database accepted a second payment row carrying the same mp_payment_id; GetPaymentByMPID can no longer be deterministic")
	}

	// And the lookup still answers with the one row that exists.
	found, err := f.Stores.Payments.GetByMPPaymentID(ctx, mpPaymentID)
	if err != nil {
		t.Fatalf("GetByMPPaymentID: %v", err)
	}
	if found.ID != recorded.ID {
		t.Errorf("want the recorded payment %s; got %s", recorded.ID, found.ID)
	}
}

// A voided counter payment is a reversed record. It is newer than the booking's
// unpaid MercadoPago checkout row, so without an explicit exclusion it was the row
// the webhook, the refund and the cancel path read as "the booking's payment": its
// amount became the expected charge of a genuine online payment and its status
// refused the write.
func TestGetPaymentByBookingIDIgnoresAVoidedCounterPayment(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := context.Background()

	booking := f.CreateBooking(t, datatest.BookingOptions{})
	checkout := f.CreatePayment(t, booking.ID, 150_000, 7_500, nil)
	counter := f.CreatePayment(t, booking.ID, 350_000, 0, nil)
	for _, q := range []struct {
		sql string
		id  uuid.UUID
	}{
		{`UPDATE payments SET status = 'unpaid', created_at = now() - interval '1 hour' WHERE id = $1`, checkout.ID},
		{`UPDATE payments SET status = 'voided', created_at = now() WHERE id = $1`, counter.ID},
	} {
		if _, err := f.DB.Exec(ctx, q.sql, q.id); err != nil {
			t.Fatalf("%s: %v", q.sql, err)
		}
	}

	found, err := f.Stores.Payments.GetByBookingID(f.Scoped(ctx), booking.ID)
	if err != nil {
		t.Fatalf("GetByBookingID: %v", err)
	}
	if found.ID != checkout.ID {
		t.Fatalf("lookup returned %s (status %s); want the unpaid checkout row %s", found.ID, found.Status, checkout.ID)
	}

	// Nothing but voided rows: the booking has no payment as far as these callers go.
	if _, err := f.DB.Exec(ctx, `DELETE FROM payments WHERE id = $1`, checkout.ID); err != nil {
		t.Fatalf("deleting the checkout row: %v", err)
	}
	if _, err := f.Stores.Payments.GetByBookingID(f.Scoped(ctx), booking.ID); err == nil {
		t.Error("a booking holding only a voided payment must read as having none")
	}
}
