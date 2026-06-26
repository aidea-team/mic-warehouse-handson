package entities

import "fmt"

// InventoryLevel is an entity *inside* the Article aggregate: the stock at one
// location. It has identity (ID) but is loaded and saved only through Article,
// and it has NO repository of its own. Its mutators are unexported on purpose —
// only Article (same package) may drive them, which is how the aggregate
// boundary stays intact.
//
// Invariants enforced here: quantity >= 0, reserved >= 0, reserved <= quantity.
type InventoryLevel struct {
	id        string
	articleID string
	location  string
	quantity  int
	reserved  int
}

// newInventoryLevel constructs a level and validates its invariants. Unexported:
// callers reach inventory only through Article.
func newInventoryLevel(id, articleID, location string, quantity, reserved int) (*InventoryLevel, error) {
	if id == "" || articleID == "" || location == "" {
		return nil, fmt.Errorf("inventory level: id, articleID and location must be non-empty")
	}
	if quantity < 0 {
		return nil, fmt.Errorf("inventory level: quantity must be >= 0, got %d", quantity)
	}
	if reserved < 0 {
		return nil, fmt.Errorf("inventory level: reserved must be >= 0, got %d", reserved)
	}
	if reserved > quantity {
		return nil, fmt.Errorf("inventory level: reserved (%d) must be <= quantity (%d)", reserved, quantity)
	}
	return &InventoryLevel{id: id, articleID: articleID, location: location, quantity: quantity, reserved: reserved}, nil
}

// ID identifies the level inside the aggregate.
func (l *InventoryLevel) ID() string { return l.id }

// Location is the stock location.
func (l *InventoryLevel) Location() string { return l.location }

// Quantity is the total stock on hand.
func (l *InventoryLevel) Quantity() int { return l.quantity }

// Reserved is the amount already committed.
func (l *InventoryLevel) Reserved() int { return l.reserved }

// Available is quantity minus reserved.
func (l *InventoryLevel) Available() int { return l.quantity - l.reserved }

// adjust moves quantity by delta (positive or negative), keeping the invariants.
// Unexported: only Article may call it.
func (l *InventoryLevel) adjust(delta int) error {
	next := l.quantity + delta
	if next < 0 {
		return fmt.Errorf("inventory level: adjust by %d would make quantity negative (current %d)", delta, l.quantity)
	}
	if l.reserved > next {
		return fmt.Errorf("inventory level: adjust by %d would leave reserved (%d) above quantity (%d)", delta, l.reserved, next)
	}
	l.quantity = next
	return nil
}

// reserve commits qty units, never letting reserved exceed quantity.
// Unexported: only Article may call it.
func (l *InventoryLevel) reserve(qty int) error {
	if qty <= 0 {
		return fmt.Errorf("inventory level: reserve quantity must be > 0, got %d", qty)
	}
	if l.reserved+qty > l.quantity {
		return fmt.Errorf("inventory level: cannot reserve %d, only %d available", qty, l.Available())
	}
	l.reserved += qty
	return nil
}
