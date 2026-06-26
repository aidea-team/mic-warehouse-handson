package entities

import (
	"testing"

	"warehouse.local/core/events"
)

// helper: a valid article at price 10.00 EUR.
func newTestArticle(t *testing.T) *Article {
	t.Helper()
	sku, err := NewSKU("SW-0025")
	if err != nil {
		t.Fatalf("sku: %v", err)
	}
	price, err := NewMoney(1000, "EUR")
	if err != nil {
		t.Fatalf("money: %v", err)
	}
	a, err := NewArticle("art-1", "Plugin Silver Suite", sku, price)
	if err != nil {
		t.Fatalf("NewArticle: %v", err)
	}
	return a
}

func TestNewArticle_RejectsBadInput(t *testing.T) {
	sku, _ := NewSKU("SW-0025")
	price, _ := NewMoney(1000, "EUR")
	zeroPrice, _ := NewMoney(0, "EUR")

	if _, err := NewArticle("", "name", sku, price); err == nil {
		t.Error("empty id should be rejected")
	}
	if _, err := NewArticle("id", "", sku, price); err == nil {
		t.Error("empty name should be rejected")
	}
	if _, err := NewArticle("id", "name", SKU{}, price); err == nil {
		t.Error("zero SKU should be rejected")
	}
	if _, err := NewArticle("id", "name", sku, zeroPrice); err == nil {
		t.Error("price 0 should be rejected (price must be > 0)")
	}
}

func TestNewArticle_RecordsArticleCreated(t *testing.T) {
	a := newTestArticle(t)
	evs := a.PullEvents()
	if len(evs) != 1 {
		t.Fatalf("expected 1 pending event, got %d", len(evs))
	}
	ev, ok := evs[0].(events.ArticleCreated)
	if !ok {
		t.Fatalf("expected ArticleCreated, got %T", evs[0])
	}
	if ev.ArticleID != "art-1" || ev.SKU != "SW-0025" || ev.PriceCents != 1000 || ev.Currency != "EUR" {
		t.Errorf("ArticleCreated carries wrong data: %+v", ev)
	}
	// PullEvents drains.
	if len(a.PullEvents()) != 0 {
		t.Error("PullEvents should drain the pending list")
	}
}

func TestChangePrice_KeepsCurrencyAndRecordsFact(t *testing.T) {
	a := newTestArticle(t)
	a.PullEvents() // drop ArticleCreated

	if err := a.ChangePrice(2500); err != nil {
		t.Fatalf("ChangePrice: %v", err)
	}
	if a.Price().Cents() != 2500 || a.Price().Currency() != "EUR" {
		t.Errorf("price after change = %s, want 25.00 EUR", a.Price())
	}
	evs := a.PullEvents()
	if len(evs) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evs))
	}
	pc, ok := evs[0].(events.PriceChanged)
	if !ok {
		t.Fatalf("expected PriceChanged, got %T", evs[0])
	}
	if pc.OldCents != 1000 || pc.NewCents != 2500 || pc.Currency != "EUR" {
		t.Errorf("PriceChanged carries wrong data: %+v", pc)
	}
}

func TestChangePrice_RejectsNonPositive(t *testing.T) {
	a := newTestArticle(t)
	if err := a.ChangePrice(0); err == nil {
		t.Error("ChangePrice(0) should be rejected (price must be > 0)")
	}
	if err := a.ChangePrice(-100); err == nil {
		t.Error("ChangePrice(-100) should be rejected")
	}
}

func TestAdjustInventory_CreatesLevelAndRecordsFact(t *testing.T) {
	a := newTestArticle(t)
	a.PullEvents()

	if err := a.AdjustInventory("milano", 10); err != nil {
		t.Fatalf("AdjustInventory: %v", err)
	}
	lvl, ok := a.InventoryAt("milano")
	if !ok || lvl.Quantity() != 10 || lvl.Reserved() != 0 || lvl.Available() != 10 {
		t.Fatalf("level after adjust = %+v ok=%v", lvl, ok)
	}
	evs := a.PullEvents()
	ia, ok := evs[0].(events.InventoryAdjusted)
	if !ok || ia.Delta != 10 || ia.NewQuantity != 10 || ia.Location != "milano" {
		t.Errorf("InventoryAdjusted wrong: %+v", evs[0])
	}
}

func TestAdjustInventory_CannotGoNegative(t *testing.T) {
	a := newTestArticle(t)
	if err := a.AdjustInventory("milano", -5); err == nil {
		t.Error("adjusting below zero should be rejected")
	}
}

func TestReserveStock_EnforcesReservedLEQuantity(t *testing.T) {
	a := newTestArticle(t)
	if err := a.AdjustInventory("milano", 10); err != nil {
		t.Fatal(err)
	}
	a.PullEvents()

	// Reserve within stock: ok.
	if err := a.ReserveStock("milano", 6); err != nil {
		t.Fatalf("reserve 6 of 10: %v", err)
	}
	lvl, _ := a.InventoryAt("milano")
	if lvl.Reserved() != 6 || lvl.Available() != 4 {
		t.Errorf("after reserve: reserved=%d available=%d", lvl.Reserved(), lvl.Available())
	}
	evs := a.PullEvents()
	if sr, ok := evs[0].(events.StockReserved); !ok || sr.Quantity != 6 {
		t.Errorf("StockReserved wrong: %+v", evs[0])
	}

	// Over-reserve the remaining 4: must fail and leave reserved untouched.
	if err := a.ReserveStock("milano", 5); err == nil {
		t.Error("reserving more than available should be rejected")
	}
	lvl, _ = a.InventoryAt("milano")
	if lvl.Reserved() != 6 {
		t.Errorf("failed reserve must not mutate: reserved=%d", lvl.Reserved())
	}
}

func TestReserveStock_RejectsUnknownLocation(t *testing.T) {
	a := newTestArticle(t)
	if err := a.ReserveStock("roma", 1); err == nil {
		t.Error("reserving at a location with no stock should be rejected")
	}
}

func TestAdjustInventory_CannotDropBelowReserved(t *testing.T) {
	a := newTestArticle(t)
	if err := a.AdjustInventory("milano", 10); err != nil {
		t.Fatal(err)
	}
	if err := a.ReserveStock("milano", 8); err != nil {
		t.Fatal(err)
	}
	// Dropping quantity to 5 would leave reserved (8) > quantity (5): reject.
	if err := a.AdjustInventory("milano", -5); err == nil {
		t.Error("adjust that pushes quantity below reserved should be rejected")
	}
}
