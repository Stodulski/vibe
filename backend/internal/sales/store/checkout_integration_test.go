//go:build integration

package store_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/stodulski/vibe-server/internal/audit"
	bookingstore "github.com/stodulski/vibe-server/internal/bookings/store"
	"github.com/stodulski/vibe-server/internal/cashbox"
	cashboxstore "github.com/stodulski/vibe-server/internal/cashbox/store"
	"github.com/stodulski/vibe-server/internal/data"
	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
	reportstore "github.com/stodulski/vibe-server/internal/reporting/store"
	salestore "github.com/stodulski/vibe-server/internal/sales/store"
	"github.com/stodulski/vibe-server/internal/timezone"
)

// artDay is the Argentina calendar day, as bookings.date stores it.
func artDay(at time.Time) time.Time {
	local := at.In(timezone.Argentina)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

// bookingOn inserts a booking on the given day. Fixture bookings default to a
// week ahead; the due list works by day, so these tests place them explicitly.
func bookingOn(t *testing.T, f *datatest.Fixture, day time.Time, opts datatest.BookingOptions) *bookingstore.Booking {
	t.Helper()
	b := f.NewBooking(opts)
	b.Date = day
	if err := f.Stores.Bookings.Insert(f.Scoped(context.Background()), b); err != nil {
		t.Fatalf("inserting booking: %v", err)
	}
	return b
}

func countRows(t *testing.T, f *datatest.Fixture, query string, args ...any) int {
	t.Helper()
	var n int
	if err := f.DB.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("counting rows: %v", err)
	}
	return n
}

func paymentsSum(t *testing.T, f *datatest.Fixture, bookingID uuid.UUID) int {
	t.Helper()
	return countRows(t, f, `SELECT COALESCE(SUM(amount), 0)::int FROM payments WHERE booking_id = $1`, bookingID)
}

func stockOf(t *testing.T, f *datatest.Fixture, productID uuid.UUID) int {
	t.Helper()
	return countRows(t, f, `SELECT stock_on_hand FROM products WHERE id = $1`, productID)
}

// TestIntegration_CheckoutBookingOnlyCollectsTheBalanceAsOneCounterPayment:
// a checkout with no product lines has no sale. It records the balance as one
// payment through the booking payment logic, moves the booking to fully_paid,
// and returns the booking line for the response.
func TestIntegration_CheckoutBookingOnlyCollectsTheBalanceAsOneCounterPayment(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	openSession(t, f, 0)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})

	res, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil)
	if err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	if res.Sale != nil {
		t.Fatalf("booking-only checkout created a sale: %+v", res.Sale)
	}
	if len(res.BookingLines) != 1 || res.BookingLines[0].Amount != 350_000 || res.BookingLines[0].BookingID != booking.ID {
		t.Fatalf("want one booking line for 350000; got %+v", res.BookingLines)
	}
	if res.BookingLines[0].CourtName == "" || res.BookingLines[0].ClientName == "" {
		t.Errorf("booking line lacks its court or client summary: %+v", res.BookingLines[0])
	}
	if _, _, refund := f.ReadBookingState(t, booking.ID); refund != "none" {
		t.Errorf("refund status changed: %q", refund)
	}
	if got := countRows(t, f, `SELECT COUNT(*)::int FROM sales WHERE complex_id = $1`, f.ComplexID); got != 0 {
		t.Errorf("want no sale rows; got %d", got)
	}
	if _, collection, _ := f.ReadBookingState(t, booking.ID); collection != "fully_paid" {
		t.Errorf("collection = %q; want fully_paid", collection)
	}
	if got := paymentsSum(t, f, booking.ID); got != 350_000 {
		t.Errorf("payments for the booking sum to %d; want exactly the balance 350000", got)
	}
}

// TestIntegration_CheckoutMixedCountsTheSaleOnceAndLinksTheBalance: products
// and a balance in one checkout. The sale's cash income carries the products
// only; the balance lives once, in its payments row, and is linked to the sale.
func TestIntegration_CheckoutMixedCountsTheSaleOnceAndLinksTheBalance(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Paddle rental grip", 800, true)
	openSession(t, f, 0)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})

	res, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID,
		[]salestore.ItemInput{{ProductID: product.ID, Quantity: 2}},
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "transfer", nil)
	if err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	if res.Sale == nil || res.Sale.Total != 1_600 {
		t.Fatalf("want a sale totalling the products (1600); got %+v", res.Sale)
	}
	if got := countRows(t, f, `SELECT amount FROM cash_movements WHERE id = $1`, *res.Sale.CashMovementID); got != 1_600 {
		t.Errorf("sale cash income = %d; want the products total only (1600)", got)
	}
	if got := paymentsSum(t, f, booking.ID); got != 350_000 {
		t.Errorf("booking payments sum to %d; want 350000 once", got)
	}
	lines, err := f.Stores.Sales.ListBookingPaymentsByEntryIDs(ctx, f.ComplexID, []uuid.UUID{res.Sale.ID})
	if err != nil {
		t.Fatalf("ListBookingPaymentsByEntryIDs: %v", err)
	}
	if got := lines[res.Sale.ID]; len(got) != 1 || got[0].Amount != 350_000 || got[0].BookingID != booking.ID {
		t.Fatalf("sale should link the balance once; got %+v", got)
	}
	if _, collection, _ := f.ReadBookingState(t, booking.ID); collection != "fully_paid" {
		t.Errorf("collection = %q; want fully_paid", collection)
	}
}

// TestIntegration_CheckoutRefusesAStaleBalanceAndRecordsNothing: an amount
// that differs from the booking's remaining balance is refused, and the whole
// checkout rolls back, products included.
func TestIntegration_CheckoutRefusesAStaleBalanceAndRecordsNothing(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Stale cart snack", 300, true)
	openSession(t, f, 0)
	if _, _, _, err := f.Stores.Sales.Create(ctx, f.ComplexID, f.UserID,
		[]salestore.ItemInput{{ProductID: product.ID, Quantity: 5}}, "cash", nil); err != nil {
		t.Fatalf("seed stock: %v", err)
	}
	before := stockOf(t, f, product.ID)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})

	_, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID,
		[]salestore.ItemInput{{ProductID: product.ID, Quantity: 2}},
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 300_000}}, "cash", nil)
	if !errors.Is(err, salestore.ErrBookingBalanceMismatch) {
		t.Fatalf("want ErrBookingBalanceMismatch; got %v", err)
	}
	if got := stockOf(t, f, product.ID); got != before {
		t.Errorf("stock moved to %d on a refused checkout; want %d", got, before)
	}
	if got := paymentsSum(t, f, booking.ID); got != 0 {
		t.Errorf("a refused checkout recorded %d of payments", got)
	}
	if _, collection, _ := f.ReadBookingState(t, booking.ID); collection != "deposit_paid" {
		t.Errorf("collection = %q; want the booking untouched at deposit_paid", collection)
	}
}

// TestIntegration_CheckoutRefusesABookingThatCannotTakeAPayment covers the
// refusals that answer without recording anything. A pending booking is
// confirmed from the booking panel, never by a checkout.
func TestIntegration_CheckoutRefusesABookingThatCannotTakeAPayment(t *testing.T) {
	tests := []struct {
		name    string
		opts    datatest.BookingOptions
		amount  int
		wantErr error
	}{
		{"fully paid", datatest.BookingOptions{Status: "confirmed", CollectionStatus: "fully_paid", DepositAmount: 500_000}, 0, salestore.ErrBookingAlreadyPaid},
		{"cancelled", datatest.BookingOptions{Status: "cancelled", CollectionStatus: "deposit_paid"}, 350_000, salestore.ErrBookingNotPayable},
		{"no-show", datatest.BookingOptions{Status: "no_show", CollectionStatus: "unpaid"}, 500_000, salestore.ErrBookingNotPayable},
		{"pending", datatest.BookingOptions{Status: "pending", CollectionStatus: "unpaid"}, 500_000, salestore.ErrBookingNotPayable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := datatest.Isolated(t)
			ctx := f.Scoped(context.Background())
			openSession(t, f, 0)
			tt.opts.StartTime, tt.opts.EndTime = "18:00", "19:00"
			booking := bookingOn(t, f, artDay(time.Now()), tt.opts)
			amount := tt.amount
			if amount == 0 {
				amount = 1
			}
			_, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
				[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: amount}}, "cash", nil)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("want %v; got %v", tt.wantErr, err)
			}
			if got := paymentsSum(t, f, booking.ID); got != 0 {
				t.Errorf("a refused checkout recorded %d of payments", got)
			}
		})
	}
}

// TestIntegration_CheckoutWithNoOpenSessionRefuses: a checkout is cash-session
// work, so it is refused with nothing open, balances included.
func TestIntegration_CheckoutWithNoOpenSessionRefuses(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})

	_, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil)
	if !errors.Is(err, salestore.ErrNoOpenCashSession) {
		t.Fatalf("want ErrNoOpenCashSession; got %v", err)
	}
	if got := paymentsSum(t, f, booking.ID); got != 0 {
		t.Errorf("a refused checkout recorded %d of payments", got)
	}
}

// TestIntegration_TwoCheckoutsForOneBalanceLetOneWin: two cashiers cannot both
// collect the same balance. The second waits on the booking row, re-reads it
// fully paid, and is refused.
func TestIntegration_TwoCheckoutsForOneBalanceLetOneWin(t *testing.T) {
	// Two goroutines need two connections: only the shared fixture has a pool.
	f := datatest.Shared(t)
	ctx := f.Scoped(context.Background())
	openSession(t, f, 0)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})

	var wg sync.WaitGroup
	errs := make([]error, 2)
	start := make(chan struct{})
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, errs[i] = f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
				[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil)
		}(i)
	}
	close(start)
	wg.Wait()

	won, lost := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			won++
		case errors.Is(err, salestore.ErrBookingAlreadyPaid):
			lost++
		default:
			t.Fatalf("unexpected error from a racing checkout: %v", err)
		}
	}
	if won != 1 || lost != 1 {
		t.Fatalf("want one win and one ErrBookingAlreadyPaid; got %d wins, %d losses", won, lost)
	}
	if got := paymentsSum(t, f, booking.ID); got != 350_000 {
		t.Errorf("the balance was collected %d times in total; want exactly 350000", got)
	}
}

// TestIntegration_ListBalancesDueFiltersByDayStatusAndBalance pins the sell
// page's list: one day, owed money only, sorted by start time, with the status
// rules (only confirmed and completed bookings; a pending one is confirmed from
// the booking panel first).
func TestIntegration_ListBalancesDueFiltersByDayStatusAndBalance(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	today := artDay(time.Now())
	tomorrow := today.AddDate(0, 0, 1)

	deposit := bookingOn(t, f, today, datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00", Price: 500_000, DepositAmount: 150_000})
	unpaid := bookingOn(t, f, today, datatest.BookingOptions{StartTime: "17:00", EndTime: "18:00", Status: "confirmed", CollectionStatus: "unpaid", DepositAmount: 0, Price: 500_000})
	bookingOn(t, f, today, datatest.BookingOptions{StartTime: "16:00", EndTime: "17:00", Status: "pending", CollectionStatus: "unpaid", DepositAmount: 0, Price: 500_000})
	bookingOn(t, f, today, datatest.BookingOptions{StartTime: "19:00", EndTime: "20:00", Status: "confirmed", CollectionStatus: "fully_paid", DepositAmount: 500_000, Price: 500_000})
	bookingOn(t, f, today, datatest.BookingOptions{StartTime: "20:00", EndTime: "21:00", Status: "cancelled", CollectionStatus: "deposit_paid", DepositAmount: 150_000, Price: 500_000})
	bookingOn(t, f, today, datatest.BookingOptions{StartTime: "21:00", EndTime: "22:00", Status: "no_show", CollectionStatus: "unpaid", DepositAmount: 0, Price: 500_000})
	bookingOn(t, f, today, datatest.BookingOptions{StartTime: "22:00", EndTime: "23:00", Status: "completed", CollectionStatus: "deposit_paid", DepositAmount: 500_000, Price: 500_000})
	bookingOn(t, f, tomorrow, datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00", Price: 500_000, DepositAmount: 150_000})

	due, err := f.Stores.Sales.ListBalancesDue(ctx, f.ComplexID, today)
	if err != nil {
		t.Fatalf("ListBalancesDue: %v", err)
	}
	want := []struct {
		id        uuid.UUID
		remaining int
	}{
		{unpaid.ID, 500_000},
		{deposit.ID, 350_000},
	}
	if len(due) != len(want) {
		t.Fatalf("want %d bookings due; got %d: %+v", len(want), len(due), due)
	}
	for i, w := range want {
		if due[i].BookingID != w.id || due[i].Remaining != w.remaining {
			t.Errorf("row %d = %s remaining %d; want %s remaining %d", i, due[i].BookingID, due[i].Remaining, w.id, w.remaining)
		}
	}
}

// TestIntegration_CheckoutCountsTheBalanceOnceInExpectedCash reads the two
// figures expected cash is built from (cashbox.Service.buildSummary): cash
// booking payments in the session window, and the session's sale income. The
// balance must appear in exactly one of them.
func TestIntegration_CheckoutCountsTheBalanceOnceInExpectedCash(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Expected cash snack", 800, false)
	session := openSession(t, f, 0)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})

	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID,
		[]salestore.ItemInput{{ProductID: product.ID, Quantity: 2}},
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil); err != nil {
		t.Fatalf("Checkout: %v", err)
	}

	methods, err := f.Stores.Reports.PaymentSummaryByMethodWindow(ctx, f.ComplexID, session.OpenedAt, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatalf("PaymentSummaryByMethodWindow: %v", err)
	}
	cashBookings := 0
	for _, m := range methods {
		if m.Method == "cash" {
			cashBookings += m.Amount + m.ServiceFee
		}
	}
	if cashBookings != 350_000 {
		t.Errorf("cash booking payments in the session = %d; want the balance once (350000)", cashBookings)
	}
	cashSales := countRows(t, f, `SELECT COALESCE(SUM(amount), 0)::int FROM cash_movements WHERE session_id = $1 AND kind = 'income' AND category = 'sale'`, session.ID)
	if cashSales != 1_600 {
		t.Errorf("sale income in the session = %d; want the products only (1600)", cashSales)
	}
}

// listSales reads every page of the sales list through the store, the way the
// sell page pages through it, newest first. The guard bounds a cursor that
// never ends.
func listSales(t *testing.T, f *datatest.Fixture, sessionID *uuid.UUID, limit int) []*salestore.Sale {
	t.Helper()
	ctx := f.Scoped(context.Background())
	var out []*salestore.Sale
	cursor := ""
	for range 100 {
		page, meta, err := f.Stores.Sales.ListByComplex(ctx, f.ComplexID, sessionID, data.Filters{Limit: limit, Cursor: cursor})
		if err != nil {
			t.Fatalf("listing sales: %v", err)
		}
		out = append(out, page...)
		if !meta.HasMore {
			return out
		}
		cursor = meta.NextCursor
	}
	t.Fatal("the sales list never ended")
	return nil
}

// TestIntegration_ListShowsABalanceOnlyCheckoutBesideTheProductSales: a
// checkout that collected only court balances has no sale row, yet the
// session's sales list shows it between the product sales around it, with its
// balance lines, method and total, and it writes no cash income of its own.
func TestIntegration_ListShowsABalanceOnlyCheckoutBesideTheProductSales(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Tubo de pelotas", 800, true)
	session := openSession(t, f, 0)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})

	before, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID,
		[]salestore.ItemInput{{ProductID: product.ID, Quantity: 1}}, nil, "cash", nil)
	if err != nil {
		t.Fatalf("product checkout: %v", err)
	}
	cashBefore := countRows(t, f, `SELECT COUNT(*)::int FROM cash_movements WHERE session_id = $1`, session.ID)

	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "transfer", nil); err != nil {
		t.Fatalf("balance-only checkout: %v", err)
	}
	if got := countRows(t, f, `SELECT COUNT(*)::int FROM cash_movements WHERE session_id = $1`, session.ID); got != cashBefore {
		t.Errorf("a balance-only checkout wrote %d cash movements; want none", got-cashBefore)
	}

	after, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID,
		[]salestore.ItemInput{{ProductID: product.ID, Quantity: 2}}, nil, "cash", nil)
	if err != nil {
		t.Fatalf("second product checkout: %v", err)
	}

	entries := listSales(t, f, &session.ID, 20)
	if len(entries) != 3 {
		t.Fatalf("list holds %d entries; want the two sales and the balance checkout", len(entries))
	}
	if entries[0].ID != after.Sale.ID || entries[2].ID != before.Sale.ID {
		t.Fatalf("list is not newest first around the balance checkout: %v, %v, %v", entries[0].ID, entries[1].ID, entries[2].ID)
	}

	balance := entries[1]
	if balance.CashMovementID != nil {
		t.Errorf("balance-only entry names a cash movement %v; want none", balance.CashMovementID)
	}
	if balance.Total != 350_000 || balance.Method != "transfer" || balance.SessionID != session.ID {
		t.Errorf("balance-only entry = total %d method %q session %v; want 350000, transfer, the session", balance.Total, balance.Method, balance.SessionID)
	}
	if balance.IsVoided() {
		t.Error("balance-only entry reads as voided")
	}
	items, err := f.Stores.Sales.ListItemsBySaleIDs(ctx, f.ComplexID, []uuid.UUID{balance.ID})
	if err != nil {
		t.Fatalf("items of the balance-only entry: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("balance-only entry has %d product lines; want none", len(items))
	}
	lines, err := f.Stores.Sales.ListBookingPaymentsByEntryIDs(ctx, f.ComplexID, []uuid.UUID{balance.ID})
	if err != nil {
		t.Fatalf("balance lines of the entry: %v", err)
	}
	if got := lines[balance.ID]; len(got) != 1 || got[0].Amount != 350_000 || got[0].BookingID != booking.ID {
		t.Errorf("balance-only entry lines = %+v; want the one 350000 balance of the booking", got)
	}

	if got := listSales(t, f, nil, 20); len(got) != 3 {
		t.Errorf("complex-wide list holds %d entries; want 3", len(got))
	}
}

// TestIntegration_ListPagesThroughBalanceOnlyCheckoutsInOrder: the sales list
// is one keyset page sequence. A page of one entry at a time must visit every
// entry, product sales and balance checkouts alike, in the same order a single
// page returns them.
func TestIntegration_ListPagesThroughBalanceOnlyCheckoutsInOrder(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Overgrip", 800, true)
	openSession(t, f, 0)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{StartTime: "18:00", EndTime: "19:00"})

	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID,
		[]salestore.ItemInput{{ProductID: product.ID, Quantity: 1}}, nil, "cash", nil); err != nil {
		t.Fatalf("product checkout: %v", err)
	}
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil); err != nil {
		t.Fatalf("balance-only checkout: %v", err)
	}
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID,
		[]salestore.ItemInput{{ProductID: product.ID, Quantity: 1}}, nil, "cash", nil); err != nil {
		t.Fatalf("second product checkout: %v", err)
	}

	whole := listSales(t, f, nil, 20)
	paged := listSales(t, f, nil, 1)
	if len(whole) != 3 || len(paged) != 3 {
		t.Fatalf("whole list %d entries, paged list %d; want 3 and 3", len(whole), len(paged))
	}
	for i := range whole {
		if paged[i].ID != whole[i].ID {
			t.Errorf("page %d holds entry %v; the single page holds %v", i, paged[i].ID, whole[i].ID)
		}
	}
}

// cashCollected is what the till's expected cash counts from booking payments
// (reportstore.PaymentSummaryByMethodWindow, cash only) since the session opened.
func cashCollected(t *testing.T, f *datatest.Fixture, from time.Time) int {
	t.Helper()
	rows, err := (&reportstore.Store{DB: f.DB}).PaymentSummaryByMethodWindow(f.Scoped(context.Background()), f.ComplexID, from, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("PaymentSummaryByMethodWindow: %v", err)
	}
	total := 0
	for _, r := range rows {
		if r.Method == "cash" {
			total += int(r.Amount + r.ServiceFee)
		}
	}
	return total
}

func readDeposit(t *testing.T, f *datatest.Fixture, bookingID uuid.UUID) int {
	t.Helper()
	return countRows(t, f, `SELECT deposit_amount FROM bookings WHERE id = $1`, bookingID)
}

func paymentStatuses(t *testing.T, f *datatest.Fixture, bookingID uuid.UUID) map[string]int {
	t.Helper()
	rows, err := f.DB.Query(context.Background(), `SELECT status::text, COUNT(*)::int FROM payments WHERE booking_id = $1 GROUP BY status`, bookingID)
	if err != nil {
		t.Fatalf("reading payment statuses: %v", err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			t.Fatalf("scanning payment statuses: %v", err)
		}
		out[status] = n
	}
	return out
}

// unpaidBooking is a booking nothing was collected for. Its deposit_amount is the
// 150000 the fixture plans, as a manual booking created without a payment keeps
// the complex's deposit percentage: it is not money and must survive a void as is.
func unpaidBooking(t *testing.T, f *datatest.Fixture, start, end string) *bookingstore.Booking {
	t.Helper()
	return bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{
		StartTime: start, EndTime: end, Price: 350_000, CollectionStatus: bookingstore.CollectionStatusUnpaid,
	})
}

// depositPaidBooking is a booking whose deposit (100000 of 350000) was already
// paid, with the payment row that proves it, the way a MercadoPago deposit or an
// earlier counter payment leaves it.
func depositPaidBooking(t *testing.T, f *datatest.Fixture, start, end string) *bookingstore.Booking {
	t.Helper()
	b := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{
		StartTime: start, EndTime: end, Price: 350_000, DepositAmount: 100_000,
		CollectionStatus: bookingstore.CollectionStatusDepositPaid,
	})
	f.CreatePayment(t, b.ID, 100_000, 0, nil)
	return b
}

// TestIntegration_VoidBalanceOnlyCheckoutGivesEachBookingItsBalanceBack: voiding
// a checkout that collected two balances (one booking unpaid before, one with a
// deposit already in) voids both payments, returns each booking to exactly what
// it was, marks the entry voided in the list and takes the cash out of the till's
// expected cash: the amount is not counted twice and not left in.
func TestIntegration_VoidBalanceOnlyCheckoutGivesEachBookingItsBalanceBack(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	session := openSession(t, f, 0)
	unpaid := unpaidBooking(t, f, "18:00", "19:00")
	deposited := depositPaidBooking(t, f, "20:00", "21:00")
	// A deposit an owner stated at the counter without naming a payment method has
	// no payment row: the void must still give it back as a deposit, not as unpaid.
	ledgerless := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{
		StartTime: "22:00", EndTime: "23:00", Price: 350_000, DepositAmount: 100_000,
		CollectionStatus: bookingstore.CollectionStatusDepositPaid,
	})
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil, []salestore.BookingPaymentInput{
		{BookingID: unpaid.ID, Amount: 350_000},
		{BookingID: deposited.ID, Amount: 250_000},
		{BookingID: ledgerless.ID, Amount: 250_000},
	}, "cash", nil); err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	if got := cashCollected(t, f, session.OpenedAt); got != 950_000 {
		t.Fatalf("setup: counted cash = %d; want the three balances (850000) plus the 100000 deposit", got)
	}
	entry := listSales(t, f, nil, 20)[0]

	res, err := f.Stores.Sales.Void(ctx, f.ComplexID, entry.ID, f.UserID, nil)
	if err != nil {
		t.Fatalf("Void: %v", err)
	}
	if !res.Sale.IsVoided() || res.Sale.ID != entry.ID || res.Sale.Total != 850_000 {
		t.Errorf("voided entry = %+v; want the same entry, voided, total 850000", res.Sale)
	}
	if len(res.Reversals) != 3 {
		t.Fatalf("want three reversals; got %+v", res.Reversals)
	}
	wantAfter := map[uuid.UUID]string{unpaid.ID: "unpaid", deposited.ID: "deposit_paid", ledgerless.ID: "deposit_paid"}
	for _, rev := range res.Reversals {
		if rev.CollectionBefore != "fully_paid" || rev.CollectionAfter != wantAfter[rev.BookingID] {
			t.Errorf("reversal of booking %s = %s -> %s; want fully_paid -> %s", rev.BookingID, rev.CollectionBefore, rev.CollectionAfter, wantAfter[rev.BookingID])
		}
	}

	if _, collection, _ := f.ReadBookingState(t, unpaid.ID); collection != "unpaid" {
		t.Errorf("unpaid-before booking collection = %q; want unpaid", collection)
	}
	if _, collection, _ := f.ReadBookingState(t, deposited.ID); collection != "deposit_paid" {
		t.Errorf("deposit-before booking collection = %q; want deposit_paid", collection)
	}
	if got := readDeposit(t, f, deposited.ID); got != 100_000 {
		t.Errorf("deposit_amount = %d; want the 100000 it had before", got)
	}
	if _, collection, _ := f.ReadBookingState(t, ledgerless.ID); collection != "deposit_paid" || readDeposit(t, f, ledgerless.ID) != 100_000 {
		t.Errorf("payment-less deposit booking = %q / %d; want deposit_paid / 100000", collection, readDeposit(t, f, ledgerless.ID))
	}
	if got := readDeposit(t, f, unpaid.ID); got != 150_000 {
		t.Errorf("the unpaid booking's planned deposit_amount = %d; want it untouched (150000)", got)
	}
	if got := paymentStatuses(t, f, unpaid.ID); got["voided"] != 1 || len(got) != 1 {
		t.Errorf("unpaid booking payments = %v; want its one payment voided", got)
	}
	if got := paymentStatuses(t, f, deposited.ID); got["voided"] != 1 || got["deposit_paid"] != 1 {
		t.Errorf("deposit booking payments = %v; want the balance voided and the deposit untouched", got)
	}
	// Only the deposit still counts: the 850000 collected here left the till.
	if got := cashCollected(t, f, session.OpenedAt); got != 100_000 {
		t.Errorf("counted cash after the void = %d; want only the 100000 deposit", got)
	}
	if got := countRows(t, f, `SELECT COUNT(*)::int FROM cash_movements WHERE session_id = $1 AND kind = 'expense'`, session.ID); got != 0 {
		t.Errorf("the void wrote %d expense movements; the payments' status is what removes the cash, an expense would subtract it twice", got)
	}

	listed := listSales(t, f, nil, 20)
	if len(listed) != 1 || !listed[0].IsVoided() || listed[0].VoidedBy == nil || *listed[0].VoidedBy != f.UserID {
		t.Errorf("list = %+v; want the one entry, voided by the actor", listed)
	}
	if got, err := f.Stores.Sales.GetByID(ctx, f.ComplexID, entry.ID); err != nil || !got.IsVoided() {
		t.Errorf("GetByID after the void = %+v, %v; want voided", got, err)
	}

	if _, err := f.Stores.Sales.Void(ctx, f.ComplexID, entry.ID, f.UserID, nil); !errors.Is(err, salestore.ErrAlreadyVoided) {
		t.Errorf("second void = %v; want ErrAlreadyVoided", err)
	}
	if _, collection, _ := f.ReadBookingState(t, unpaid.ID); collection != "unpaid" {
		t.Errorf("a second void moved the booking to %q", collection)
	}
}

// TestIntegration_VoidedBalanceCanBeCollectedAgain: the reverted booking is back
// on the balances-due list with the same balance and takes the same checkout.
func TestIntegration_VoidedBalanceCanBeCollectedAgain(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	session := openSession(t, f, 0)
	booking := depositPaidBooking(t, f, "18:00", "19:00")
	pay := []salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 250_000}}
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil, pay, "cash", nil); err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	if _, err := f.Stores.Sales.Void(ctx, f.ComplexID, listSales(t, f, nil, 20)[0].ID, f.UserID, nil); err != nil {
		t.Fatalf("Void: %v", err)
	}

	due, err := f.Stores.Sales.ListBalancesDue(ctx, f.ComplexID, artDay(time.Now()))
	if err != nil {
		t.Fatalf("ListBalancesDue: %v", err)
	}
	if len(due) != 1 || due[0].BookingID != booking.ID || due[0].Remaining != 250_000 || due[0].Paid != 100_000 {
		t.Fatalf("balances due = %+v; want the booking owing the same 250000", due)
	}
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil, pay, "cash", nil); err != nil {
		t.Fatalf("collecting the reverted balance again: %v", err)
	}
	if _, collection, _ := f.ReadBookingState(t, booking.ID); collection != "fully_paid" {
		t.Errorf("collection = %q; want fully_paid again", collection)
	}
	if got := cashCollected(t, f, session.OpenedAt); got != 350_000 {
		t.Errorf("counted cash = %d; want the deposit plus the balance once (350000), not the voided one", got)
	}
}

// TestIntegration_VoidMixedCheckoutVoidsTheSaleToo: a checkout with products and
// a balance is voided whole: stock comes back, the sale's income is voided and
// the booking owes the balance again, from either id the list shows.
func TestIntegration_VoidMixedCheckoutVoidsTheSaleToo(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	product := insertProduct(t, f, "Mixed void grip", 800, true)
	session := openSession(t, f, 0)
	if _, _, err := f.Stores.Products.Restock(ctx, f.ComplexID, product.ID, f.UserID, 10, 5000, "cash", nil); err != nil {
		t.Fatalf("restocking before the sale: %v", err)
	}
	booking := unpaidBooking(t, f, "18:00", "19:00")
	stock := stockOf(t, f, product.ID)
	res, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID,
		[]salestore.ItemInput{{ProductID: product.ID, Quantity: 2}},
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil)
	if err != nil {
		t.Fatalf("Checkout: %v", err)
	}

	out, err := f.Stores.Sales.Void(ctx, f.ComplexID, res.Sale.ID, f.UserID, nil)
	if err != nil {
		t.Fatalf("Void: %v", err)
	}
	if !out.Sale.IsVoided() || out.Sale.ID != res.Sale.ID || out.Sale.VoidCashMovementID == nil || len(out.Reversals) != 1 {
		t.Fatalf("void result = %+v; want the sale voided with its income voided and one reversal", out)
	}
	if got := stockOf(t, f, product.ID); got != stock {
		t.Errorf("stock = %d; want the %d it had before the sale", got, stock)
	}
	if got := countRows(t, f, `SELECT COUNT(*)::int FROM cash_movements WHERE voids_movement_id = $1 AND session_id = $2`, *res.Sale.CashMovementID, session.ID); got != 1 {
		t.Errorf("want the sale income voided once in the session; got %d", got)
	}
	if _, collection, _ := f.ReadBookingState(t, booking.ID); collection != "unpaid" {
		t.Errorf("collection = %q; want unpaid", collection)
	}
	if got := cashCollected(t, f, session.OpenedAt); got != 0 {
		t.Errorf("counted cash from payments = %d; want 0", got)
	}
	if _, err := f.Stores.Sales.Void(ctx, f.ComplexID, res.Sale.ID, f.UserID, nil); !errors.Is(err, salestore.ErrAlreadyVoided) {
		t.Errorf("second void = %v; want ErrAlreadyVoided", err)
	}
}

// TestIntegration_VoidOfABalanceNeedsTheCheckoutsOwnSessionOpen: once the till
// the balance was collected in closes, the void is refused even when another
// session is open now, and with no session at all; nothing changes either time.
func TestIntegration_VoidOfABalanceNeedsTheCheckoutsOwnSessionOpen(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	first := openSession(t, f, 0)
	booking := unpaidBooking(t, f, "18:00", "19:00")
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil); err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	entry := listSales(t, f, nil, 20)[0]
	if _, err := f.Stores.Cashbox.Close(ctx, f.ComplexID, first.ID, f.UserID, 350_000, nil, cashboxstore.FixedTotals(350_000, 0, time.Now())); err != nil {
		t.Fatalf("closing the first session: %v", err)
	}

	if _, err := f.Stores.Sales.Void(ctx, f.ComplexID, entry.ID, f.UserID, nil); !errors.Is(err, salestore.ErrNoOpenCashSession) {
		t.Fatalf("void with no session open = %v; want ErrNoOpenCashSession", err)
	}
	openSession(t, f, 0)
	if _, err := f.Stores.Sales.Void(ctx, f.ComplexID, entry.ID, f.UserID, nil); !errors.Is(err, salestore.ErrCheckoutSessionClosed) {
		t.Fatalf("void from another open session = %v; want ErrCheckoutSessionClosed", err)
	}
	if _, collection, _ := f.ReadBookingState(t, booking.ID); collection != "fully_paid" {
		t.Errorf("a refused void moved the booking to %q", collection)
	}
	if got := paymentStatuses(t, f, booking.ID); got["fully_paid"] != 1 || len(got) != 1 {
		t.Errorf("payments = %v; want the one payment untouched", got)
	}
	if got, _ := f.Stores.Sales.GetByID(ctx, f.ComplexID, entry.ID); got.IsVoided() {
		t.Error("a refused void marked the entry voided")
	}
}

// TestIntegration_VoidIsAllOrNothingWhenABookingChangedSince: one booking of the
// checkout was cancelled after it was collected, so no balance of the checkout is
// given back; the other booking stays paid and its payment stays counted.
func TestIntegration_VoidIsAllOrNothingWhenABookingChangedSince(t *testing.T) {
	cases := map[string]string{
		"booking cancelled": `UPDATE bookings SET status = 'cancelled' WHERE id = $1`,
		"payment refunded":  `UPDATE payments SET status = 'refunded' WHERE booking_id = $1`,
		"refund underway":   `UPDATE bookings SET refund_status = 'pending' WHERE id = $1`,
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := datatest.Isolated(t)
			ctx := f.Scoped(context.Background())
			session := openSession(t, f, 0)
			a := unpaidBooking(t, f, "18:00", "19:00")
			b := unpaidBooking(t, f, "20:00", "21:00")
			if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil, []salestore.BookingPaymentInput{
				{BookingID: a.ID, Amount: 350_000}, {BookingID: b.ID, Amount: 350_000},
			}, "cash", nil); err != nil {
				t.Fatalf("Checkout: %v", err)
			}
			victim := a.ID
			if a.ID.String() > b.ID.String() {
				victim = b.ID // whichever sorts last, so the other is reverted before the failure
			}
			other := a.ID
			if victim == a.ID {
				other = b.ID
			}
			if _, err := f.DB.Exec(context.Background(), change, victim); err != nil {
				t.Fatalf("changing the booking: %v", err)
			}

			if _, err := f.Stores.Sales.Void(ctx, f.ComplexID, listSales(t, f, nil, 20)[0].ID, f.UserID, nil); !errors.Is(err, salestore.ErrBalanceNotReversible) {
				t.Fatalf("void = %v; want ErrBalanceNotReversible", err)
			}
			if _, collection, _ := f.ReadBookingState(t, other); collection != "fully_paid" {
				t.Errorf("the untouched booking was reverted to %q by a refused void", collection)
			}
			if got := paymentStatuses(t, f, other); got["fully_paid"] != 1 || len(got) != 1 {
				t.Errorf("the untouched booking's payments = %v; want fully_paid untouched", got)
			}
			if got, _ := f.Stores.Sales.GetByID(ctx, f.ComplexID, listSales(t, f, nil, 20)[0].ID); got.IsVoided() {
				t.Error("a refused void marked the checkout voided")
			}
			_ = session
		})
	}
}

// TestIntegration_TwoVoidsOfOneCheckoutLetOneWin: two cashiers voiding the same
// checkout cannot both revert the booking.
func TestIntegration_TwoVoidsOfOneCheckoutLetOneWin(t *testing.T) {
	f := datatest.Shared(t)
	ctx := f.Scoped(context.Background())
	openSession(t, f, 0)
	booking := unpaidBooking(t, f, "18:00", "19:00")
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil); err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	entry := listSales(t, f, nil, 20)[0]

	var wg sync.WaitGroup
	errs := make([]error, 2)
	start := make(chan struct{})
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, errs[i] = f.Stores.Sales.Void(ctx, f.ComplexID, entry.ID, f.UserID, nil)
		}(i)
	}
	close(start)
	wg.Wait()

	won, lost := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			won++
		case errors.Is(err, salestore.ErrAlreadyVoided):
			lost++
		default:
			t.Fatalf("unexpected error from a racing void: %v", err)
		}
	}
	if won != 1 || lost != 1 {
		t.Fatalf("want one win and one ErrAlreadyVoided; got %d wins, %d losses", won, lost)
	}
	if got := paymentStatuses(t, f, booking.ID); got["voided"] != 1 || len(got) != 1 {
		t.Errorf("payments = %v; want exactly one voided row", got)
	}
}

// TestIntegration_CollectionStatusStillCannotReturnToUnpaidOutsideAVoid: the
// migration's exception is for the void transaction only. A plain UPDATE of a paid
// booking back to unpaid is refused by bookings_forbid_status_reversal, and so is
// one that merely sets a different setting.
func TestIntegration_CollectionStatusStillCannotReturnToUnpaidOutsideAVoid(t *testing.T) {
	f := datatest.Isolated(t)
	booking := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{
		StartTime: "18:00", EndTime: "19:00", Price: 350_000, CollectionStatus: bookingstore.CollectionStatusFullyPaid,
	})
	ctx := context.Background()

	for name, flag := range map[string]string{"plain update": "", "flag set to something else": "yes"} {
		err := pgx.BeginFunc(ctx, f.DB, func(tx pgx.Tx) error {
			if flag != "" {
				if _, err := tx.Exec(ctx, `SELECT set_config('app.allow_collection_reversal', $1, true)`, flag); err != nil {
					return err
				}
			}
			_, err := tx.Exec(ctx, `UPDATE bookings SET collection_status = 'unpaid' WHERE id = $1`, booking.ID)
			return err
		})
		if err == nil {
			t.Errorf("%s: want the reversal trigger to refuse, got no error", name)
			continue
		}
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != "bookings_collection_status_no_return_to_unpaid" {
			t.Errorf("%s: error = %v; want bookings_collection_status_no_return_to_unpaid", name, err)
		}
	}
	if _, collection, _ := f.ReadBookingState(t, booking.ID); collection != "fully_paid" {
		t.Errorf("collection = %q; want fully_paid", collection)
	}
}

type discardAudit struct{}

func (discardAudit) Record(audit.Entry) {}

// TestIntegration_CloseExcludesAPaymentVoidedBeforeIt: the expected cash a close
// stores leaves out a counter payment voided in the same session, and it equals what
// a rebuilt summary of the closed session reports.
func TestIntegration_CloseExcludesAPaymentVoidedBeforeIt(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	session := openSession(t, f, 10_000)
	booking := unpaidBooking(t, f, "18:00", "19:00")
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil); err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	if _, err := f.Stores.Sales.Void(ctx, f.ComplexID, listSales(t, f, nil, 20)[0].ID, f.UserID, nil); err != nil {
		t.Fatalf("Void: %v", err)
	}

	svc := cashbox.NewService(f.Stores.Cashbox, &reportstore.Store{DB: f.DB}, discardAudit{})
	closed, err := svc.Close(ctx, f.ComplexID, session.ID, cashbox.Actor{UserID: &f.UserID}, f.UserID, cashbox.CloseInput{CountedCash: 10_000})
	if err != nil {
		t.Fatalf("Close: %v", err)
	}
	if closed.ExpectedCash == nil || *closed.ExpectedCash != 10_000 {
		t.Fatalf("stored expected cash = %v; want the opening 10000 alone (the voided 350000 is not in the drawer)", closed.ExpectedCash)
	}
	detail, err := svc.Get(ctx, f.ComplexID, session.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if detail.Summary.ExpectedCash != 10_000 {
		t.Errorf("rebuilt expected cash = %d; want it to agree with the stored 10000", detail.Summary.ExpectedCash)
	}
}

// TestIntegration_CloseReadsTheTotalsUnderTheSessionLock: a void that holds the
// session lock and commits while a close is waiting for it must be reflected in
// that close's expected cash. The close used to read the booking-payment totals
// before taking the lock, and stored a figure that still counted the voided payment.
func TestIntegration_CloseReadsTheTotalsUnderTheSessionLock(t *testing.T) {
	f := datatest.Shared(t)
	ctx := f.Scoped(context.Background())
	session := openSession(t, f, 10_000)
	booking := unpaidBooking(t, f, "18:00", "19:00")
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil,
		[]salestore.BookingPaymentInput{{BookingID: booking.ID, Amount: 350_000}}, "cash", nil); err != nil {
		t.Fatalf("Checkout: %v", err)
	}

	// Stand in for a void in flight: hold the session row, as a void does first.
	tx, err := f.DB.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT 1 FROM cash_sessions WHERE id = $1 FOR UPDATE`, session.ID); err != nil {
		t.Fatalf("locking the session: %v", err)
	}

	svc := cashbox.NewService(f.Stores.Cashbox, &reportstore.Store{DB: f.DB}, discardAudit{})
	type result struct {
		expected *int64
		err      error
	}
	done := make(chan result, 1)
	go func() {
		closed, err := svc.Close(ctx, f.ComplexID, session.ID, cashbox.Actor{UserID: &f.UserID}, f.UserID, cashbox.CloseInput{CountedCash: 10_000})
		if err != nil {
			done <- result{err: err}
			return
		}
		done <- result{expected: closed.ExpectedCash}
	}()

	// Let the close reach the lock and wait, then "void" the payment and release it.
	time.Sleep(300 * time.Millisecond)
	if _, err := tx.Exec(ctx, `UPDATE payments SET status = 'voided' WHERE booking_id = $1`, booking.ID); err != nil {
		t.Fatalf("voiding the payment: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}

	got := <-done
	if got.err != nil {
		t.Fatalf("Close: %v", got.err)
	}
	if got.expected == nil || *got.expected != 10_000 {
		stored := int64(-1)
		if got.expected != nil {
			stored = *got.expected
		}
		t.Fatalf("stored expected cash = %d; want 10000: the payment voided before the close took the lock is not in the drawer", stored)
	}
}

// TestIntegration_VoidRefusesACheckoutRecordedBeforeCollectionBeforeExisted: a link
// with no recorded prior state cannot be reverted safely (a deposit stated at the
// counter leaves no payment row to infer it from), so the whole void is refused and
// nothing moves.
func TestIntegration_VoidRefusesACheckoutRecordedBeforeCollectionBeforeExisted(t *testing.T) {
	f := datatest.Isolated(t)
	ctx := f.Scoped(context.Background())
	openSession(t, f, 0)
	ledgerless := bookingOn(t, f, artDay(time.Now()), datatest.BookingOptions{
		StartTime: "18:00", EndTime: "19:00", Price: 350_000, DepositAmount: 100_000,
		CollectionStatus: bookingstore.CollectionStatusDepositPaid,
	})
	other := unpaidBooking(t, f, "20:00", "21:00")
	if _, err := f.Stores.Sales.Checkout(ctx, f.ComplexID, f.UserID, nil, []salestore.BookingPaymentInput{
		{BookingID: ledgerless.ID, Amount: 250_000}, {BookingID: other.ID, Amount: 350_000},
	}, "cash", nil); err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	if _, err := f.DB.Exec(context.Background(), `UPDATE sale_booking_payments SET collection_before = NULL WHERE booking_id = $1`, ledgerless.ID); err != nil {
		t.Fatalf("clearing collection_before: %v", err)
	}

	entry := listSales(t, f, nil, 20)[0]
	if _, err := f.Stores.Sales.Void(ctx, f.ComplexID, entry.ID, f.UserID, nil); !errors.Is(err, salestore.ErrCheckoutNotVoidable) {
		t.Fatalf("void = %v; want ErrCheckoutNotVoidable", err)
	}
	for _, id := range []uuid.UUID{ledgerless.ID, other.ID} {
		if _, collection, _ := f.ReadBookingState(t, id); collection != "fully_paid" {
			t.Errorf("booking %s moved to %q by a refused void", id, collection)
		}
		if got := paymentStatuses(t, f, id); got["voided"] != 0 {
			t.Errorf("booking %s has voided payments %v after a refused void", id, got)
		}
	}
	if got, _ := f.Stores.Sales.GetByID(ctx, f.ComplexID, entry.ID); got.IsVoided() {
		t.Error("a refused void marked the checkout voided")
	}
}
