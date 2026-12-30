//go:build integration

package store_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	cashboxstore "github.com/stodulski/vibe-server/internal/cashbox/store"
	"github.com/stodulski/vibe-server/internal/data"
	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
	salestore "github.com/stodulski/vibe-server/internal/sales/store"
)

func salesCount(t *testing.T, f *datatest.Fixture) int {
	t.Helper()
	return countRows(t, f, `SELECT COUNT(*)::int FROM sales WHERE complex_id = $1`, f.ComplexID)
}

// TestIntegration_ARetriedCheckoutIsRecordedOnce: the retry after an answer that
// never arrived. Nothing here depends on Redis: the second request reaches the
// store, and must get the recorded checkout back without selling, moving stock,
// taking cash or collecting the balance again, even once the till has closed.
func TestIntegration_ARetriedCheckoutIsRecordedOnce(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Grip", 800, true)
	session := openSession(t, f, 0)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})
	items := []salestore.ItemInput{{ProductID: product.ID, Quantity: 2}}
	balances := []salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}

	first, err := f.Stores.Sales.CheckoutOnce(ctx, f.ComplexID, f.UserID, "tap-1", items, balances, "cash", nil)
	if err != nil {
		t.Fatalf("first CheckoutOnce: %v", err)
	}
	if first.Replayed {
		t.Error("the first request must not be a replay")
	}

	for _, when := range []string{"with the till open", "after the till closed"} {
		if when == "after the till closed" {
			if _, err := f.Stores.Cashbox.Close(ctx, f.ComplexID, session.ID, f.UserID, 351_600, nil, cashboxstore.FixedTotals(1600, 0, time.Now())); err != nil {
				t.Fatalf("closing the session: %v", err)
			}
		}
		again, err := f.Stores.Sales.CheckoutOnce(ctx, f.ComplexID, f.UserID, "tap-1", items, balances, "cash", nil)
		if err != nil {
			t.Fatalf("%s: %v", when, err)
		}
		if !again.Replayed || again.Sale == nil || again.Sale.ID != first.Sale.ID || again.Sale.Total != 1600 {
			t.Fatalf("%s: want the first sale replayed; got %+v", when, again)
		}
		if len(again.Items) != 1 || again.Items[0].Quantity != 2 {
			t.Errorf("%s: items = %+v", when, again.Items)
		}
		if len(again.BookingLines) != 1 || *again.BookingLines[0] != *first.BookingLines[0] {
			t.Errorf("%s: booking lines = %+v, want %+v", when, again.BookingLines, first.BookingLines)
		}
		if len(again.Warnings) != 1 || again.Warnings[0] != first.Warnings[0] {
			t.Errorf("%s: warnings = %+v, want %+v", when, again.Warnings, first.Warnings)
		}
		if got := salesCount(t, f); got != 1 {
			t.Errorf("%s: %d sales recorded; want 1", when, got)
		}
		if got := countRows(t, f, `SELECT COUNT(*)::int FROM cash_movements WHERE complex_id = $1`, f.ComplexID); got != 1 {
			t.Errorf("%s: %d cash movements; want 1", when, got)
		}
		if got := stockOf(t, f, product.ID); got != -2 {
			t.Errorf("%s: stock = %d; want -2", when, got)
		}
		if got := paymentsSum(t, f, booking.ID); got != 350_000 {
			t.Errorf("%s: balance collected %d; want 350000", when, got)
		}
	}
}

// TestIntegration_ARetriedBalanceOnlyCheckoutIsReplayed: without the key's
// record this retry was told the booking is already paid, by its own payment.
func TestIntegration_ARetriedBalanceOnlyCheckoutIsReplayed(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	openSession(t, f, 0)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})
	balances := []salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}

	first, err := f.Stores.Sales.CheckoutOnce(ctx, f.ComplexID, f.UserID, "tap-1", nil, balances, "cash", nil)
	if err != nil {
		t.Fatalf("first CheckoutOnce: %v", err)
	}
	again, err := f.Stores.Sales.CheckoutOnce(ctx, f.ComplexID, f.UserID, "tap-1", nil, balances, "cash", nil)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if !again.Replayed || again.Sale != nil || len(again.BookingLines) != 1 || again.BookingLines[0].PaymentID != first.BookingLines[0].PaymentID {
		t.Fatalf("want the first payment replayed; got %+v", again)
	}
}

// TestIntegration_AKeyIsOneCheckout: the same key with another cart is refused
// and records nothing; another key, or no key, is a new sale.
func TestIntegration_AKeyIsOneCheckout(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Grip", 800, true)
	openSession(t, f, 0)
	sell := func(key string, quantity int, method string) error {
		_, err := f.Stores.Sales.CheckoutOnce(ctx, f.ComplexID, f.UserID, key,
			[]salestore.ItemInput{{ProductID: product.ID, Quantity: quantity}}, nil, method, nil)
		return err
	}

	if err := sell("tap-1", 1, "cash"); err != nil {
		t.Fatalf("first sale: %v", err)
	}
	if err := sell("tap-1", 2, "cash"); !errors.Is(err, salestore.ErrKeyReused) {
		t.Errorf("same key, another quantity = %v; want ErrKeyReused", err)
	}
	if err := sell("tap-1", 1, "transfer"); !errors.Is(err, salestore.ErrKeyReused) {
		t.Errorf("same key, another method = %v; want ErrKeyReused", err)
	}
	if got := salesCount(t, f); got != 1 {
		t.Fatalf("%d sales after the refusals; want 1", got)
	}
	for _, key := range []string{"tap-2", "", ""} {
		if err := sell(key, 1, "cash"); err != nil {
			t.Fatalf("sale with key %q: %v", key, err)
		}
	}
	if got := salesCount(t, f); got != 4 {
		t.Errorf("%d sales; want 4", got)
	}
}

// TestIntegration_ARefusedCheckoutLeavesItsKeyFree: a refusal records nothing,
// so the same request may succeed once what refused it is fixed.
func TestIntegration_ARefusedCheckoutLeavesItsKeyFree(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Grip", 800, true)
	items := []salestore.ItemInput{{ProductID: product.ID, Quantity: 1}}

	if _, err := f.Stores.Sales.CheckoutOnce(ctx, f.ComplexID, f.UserID, "tap-1", items, nil, "cash", nil); !errors.Is(err, salestore.ErrNoOpenCashSession) {
		t.Fatalf("with no till open = %v; want ErrNoOpenCashSession", err)
	}
	openSession(t, f, 0)
	res, err := f.Stores.Sales.CheckoutOnce(ctx, f.ComplexID, f.UserID, "tap-1", items, nil, "cash", nil)
	if err != nil || res.Replayed {
		t.Fatalf("after opening the till: res %+v, err %v; want a new sale", res, err)
	}
}

// TestIntegration_ConcurrentRetriesSellOnce: a retry sent while the first
// request is still running waits for it and gets its sale.
func TestIntegration_ConcurrentRetriesSellOnce(t *testing.T) {
	f := datatest.Shared(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Grip", 800, true)
	openSession(t, f, 0)

	const attempts = 5
	ids := make([]uuid.UUID, attempts)
	errs := make([]error, attempts)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() {
			<-start
			res, err := f.Stores.Sales.CheckoutOnce(ctx, f.ComplexID, f.UserID, "tap-1",
				[]salestore.ItemInput{{ProductID: product.ID, Quantity: 1}}, nil, "cash", nil)
			if errs[i] = err; err == nil {
				ids[i] = res.Sale.ID
			}
		})
	}
	close(start)
	wg.Wait()

	for i := range attempts {
		if errs[i] != nil || ids[i] != ids[0] {
			t.Errorf("attempt %d: sale %s, err %v; want sale %s", i, ids[i], errs[i], ids[0])
		}
	}
	if got := salesCount(t, f); got != 1 {
		t.Errorf("%d sales recorded; want 1", got)
	}
}

// TestIntegration_AKeyIsScopedToItsComplex: another complex may use the same
// key, and never sees the first one's sale.
func TestIntegration_AKeyIsScopedToItsComplex(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Grip", 800, true)
	openSession(t, f, 0)
	items := []salestore.ItemInput{{ProductID: product.ID, Quantity: 1}}
	if _, err := f.Stores.Sales.CheckoutOnce(ctx, f.ComplexID, f.UserID, "tap-1", items, nil, "cash", nil); err != nil {
		t.Fatalf("first sale: %v", err)
	}

	other := uuid.New()
	otherCtx := data.ContextWithTenant(context.Background(), other)
	if _, err := f.Stores.Sales.CheckoutOnce(otherCtx, other, f.UserID, "tap-1", items, nil, "cash", nil); !errors.Is(err, salestore.ErrNoOpenCashSession) {
		t.Fatalf("another complex with the same key = %v; want its own ErrNoOpenCashSession", err)
	}
}
