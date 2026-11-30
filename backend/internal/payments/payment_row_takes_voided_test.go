package payments

import (
	"testing"

	paymentstore "github.com/stodulski/vibe-server/internal/payments/store"
)

// A voided counter payment can never take an online payment: TakePaymentRow only
// writes 'unpaid' rows, so saying yes here would requeue the webhook event until it
// died instead of giving the payment its own row.
func TestPaymentRowTakesRefusesAVoidedRow(t *testing.T) {
	voided := &paymentstore.Payment{Status: "voided", Amount: 350_000}
	if paymentRowTakes(voided, "mp-1") {
		t.Fatal("a voided row must not take an approved MercadoPago payment")
	}
	unpaid := &paymentstore.Payment{Status: "unpaid", Amount: 100_000}
	if !paymentRowTakes(unpaid, "mp-1") {
		t.Fatal("an unpaid checkout row must still take it")
	}
}
