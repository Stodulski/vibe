package sales

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/stodulski/vibe-server/internal/data"
	salestore "github.com/stodulski/vibe-server/internal/sales/store"
)

func testActor() Actor {
	id := uuid.New()
	return Actor{UserID: &id, IP: "127.0.0.1"}
}

// --- Create ------------------------------------------------------------

func TestCreateRecordsAnAuditEntry(t *testing.T) {
	sale := &salestore.Sale{ID: uuid.New(), Total: 1500}
	warnings := []salestore.StockWarning{{ProductID: uuid.New(), ProductName: "Snack", StockOnHand: -1}}
	store := &stubStore{createSale: sale, createWarnings: warnings}
	rec := &stubRecorder{}
	svc := newTestService(store, rec)

	complexID := uuid.New()
	actor := testActor()
	result, gotWarnings, err := svc.Create(t.Context(), complexID, actor, uuid.New(), CreateInput{
		Items:  []salestore.ItemInput{{ProductID: uuid.New(), Quantity: 1}},
		Method: "cash",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if result.Sale != sale {
		t.Error("want the store's sale returned")
	}
	if len(gotWarnings) != 1 {
		t.Fatalf("want the stock warning propagated; got %+v", gotWarnings)
	}
	if len(rec.entries) != 1 {
		t.Fatalf("want 1 audit entry; got %d", len(rec.entries))
	}
	entry := rec.entries[0]
	if entry.Action != "create" || entry.EntityType != "sale" {
		t.Errorf("want action=create entity_type=sale; got action=%s entity_type=%s", entry.Action, entry.EntityType)
	}
	if entry.EntityID == nil || *entry.EntityID != sale.ID {
		t.Error("audit entry's EntityID does not name the created sale")
	}
}

// --- Get / List ------------------------------------------------------------

func TestGetAttachesItems(t *testing.T) {
	sale := &salestore.Sale{ID: uuid.New()}
	items := []*salestore.SaleItem{{ID: uuid.New(), SaleID: sale.ID}}
	store := &stubStore{byID: sale, itemsBySale: items}
	svc := newTestService(store, &stubRecorder{})

	result, err := svc.Get(t.Context(), uuid.New(), sale.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0] != items[0] {
		t.Errorf("want the sale's items attached; got %+v", result.Items)
	}
}

func TestListGroupsItemsBySale(t *testing.T) {
	sale1 := &salestore.Sale{ID: uuid.New()}
	sale2 := &salestore.Sale{ID: uuid.New()}
	item1 := &salestore.SaleItem{ID: uuid.New(), SaleID: sale1.ID}
	item2 := &salestore.SaleItem{ID: uuid.New(), SaleID: sale2.ID}
	store := &stubStore{
		listSales:      []*salestore.Sale{sale1, sale2},
		itemsBySaleIDs: []*salestore.SaleItem{item1, item2},
	}
	svc := newTestService(store, &stubRecorder{})

	result, _, err := svc.List(t.Context(), uuid.New(), nil, data.Filters{Limit: 50})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("want 2 sales; got %d", len(result))
	}
	if len(result[0].Items) != 1 || result[0].Items[0] != item1 {
		t.Errorf("want sale1's own item attached; got %+v", result[0].Items)
	}
	if len(result[1].Items) != 1 || result[1].Items[0] != item2 {
		t.Errorf("want sale2's own item attached; got %+v", result[1].Items)
	}
}

// --- Void ------------------------------------------------------------------

func TestVoidRecordsAnAuditEntry(t *testing.T) {
	before := &salestore.Sale{ID: uuid.New()}
	after := &salestore.Sale{ID: before.ID}
	store := &stubStore{byID: before, voidSale: after}
	rec := &stubRecorder{}
	svc := newTestService(store, rec)

	_, err := svc.Void(t.Context(), uuid.New(), before.ID, testActor(), uuid.New(), nil)
	if err != nil {
		t.Fatalf("Void: %v", err)
	}
	if len(rec.entries) != 1 || rec.entries[0].Action != "void" {
		t.Fatalf("want 1 audit entry action=void; got %+v", rec.entries)
	}
}

// TestVoidIsAuditedEvenWhenTheItemReadFails pins the audit ordering: the void
// has committed before its items are read, and a retry would only answer
// ErrAlreadyVoided, so the audit entry must not depend on that read.
func TestVoidIsAuditedEvenWhenTheItemReadFails(t *testing.T) {
	before := &salestore.Sale{ID: uuid.New()}
	store := &stubStore{byID: before, voidSale: &salestore.Sale{ID: before.ID}, itemsBySaleErr: errors.New("read failed")}
	rec := &stubRecorder{}
	svc := newTestService(store, rec)

	if _, err := svc.Void(t.Context(), uuid.New(), before.ID, testActor(), uuid.New(), nil); err == nil {
		t.Fatal("want the read error to surface")
	}
	if len(rec.entries) != 1 || rec.entries[0].Action != "void" {
		t.Fatalf("want 1 audit entry action=void; got %+v", rec.entries)
	}
}

func TestVoidRefusesAnUnknownSale(t *testing.T) {
	store := &stubStore{getByIDErr: data.ErrRecordNotFound}
	svc := newTestService(store, &stubRecorder{})

	_, err := svc.Void(t.Context(), uuid.New(), uuid.New(), testActor(), uuid.New(), nil)
	if !errors.Is(err, data.ErrRecordNotFound) {
		t.Fatalf("want ErrRecordNotFound; got %v", err)
	}
	if store.voidCalls != 0 {
		t.Error("a void on an unknown sale must not reach the store's own Void")
	}
}

// TestVoidOfABalanceAuditsEachBookingAndRefreshesPanels pins what a void of a
// checkout with balances does beyond the sale entry: one audit entry per
// reverted payment, on its booking, and one realtime refresh.
func TestVoidOfABalanceAuditsEachBookingAndRefreshesPanels(t *testing.T) {
	entry := &salestore.Sale{ID: uuid.New()}
	b1, b2 := uuid.New(), uuid.New()
	store := &stubStore{
		byID:     entry,
		voidSale: &salestore.Sale{ID: entry.ID},
		voidReversals: []*salestore.BookingReversal{
			{PaymentID: uuid.New(), BookingID: b1, Amount: 9000, CollectionBefore: "fully_paid", CollectionAfter: "unpaid"},
			{PaymentID: uuid.New(), BookingID: b2, Amount: 4000, CollectionBefore: "fully_paid", CollectionAfter: "deposit_paid"},
		},
	}
	rec := &stubRecorder{}
	pub := &stubPublisher{}
	svc := newTestService(store, rec).WithBookingPublisher(pub)

	if _, err := svc.Void(t.Context(), uuid.New(), entry.ID, testActor(), uuid.New(), nil); err != nil {
		t.Fatalf("Void: %v", err)
	}

	if len(rec.entries) != 3 {
		t.Fatalf("want the void plus one entry per booking; got %d: %+v", len(rec.entries), rec.entries)
	}
	if rec.entries[0].Action != "void" || rec.entries[0].EntityType != "sale" {
		t.Errorf("first entry = %s/%s; want void/sale", rec.entries[0].Action, rec.entries[0].EntityType)
	}
	for i, want := range []uuid.UUID{b1, b2} {
		e := rec.entries[i+1]
		if e.Action != "void_payment" || e.EntityType != "booking" || e.EntityID == nil || *e.EntityID != want {
			t.Errorf("entry %d = %s/%s on %v; want void_payment/booking on %s", i+1, e.Action, e.EntityType, e.EntityID, want)
		}
	}
	if pub.calls != 1 {
		t.Errorf("want one booking refresh; got %d", pub.calls)
	}
}

// TestVoidOfAProductOnlySaleDoesNotTouchBookingPanels pins the other side: a
// void that reverted no balance writes only its own entry and refreshes nothing.
func TestVoidOfAProductOnlySaleDoesNotTouchBookingPanels(t *testing.T) {
	entry := &salestore.Sale{ID: uuid.New()}
	store := &stubStore{byID: entry, voidSale: &salestore.Sale{ID: entry.ID}}
	rec := &stubRecorder{}
	pub := &stubPublisher{}
	svc := newTestService(store, rec).WithBookingPublisher(pub)

	if _, err := svc.Void(t.Context(), uuid.New(), entry.ID, testActor(), uuid.New(), nil); err != nil {
		t.Fatalf("Void: %v", err)
	}
	if len(rec.entries) != 1 || pub.calls != 0 {
		t.Errorf("want 1 entry and no refresh; got %d entries, %d refreshes", len(rec.entries), pub.calls)
	}
}
