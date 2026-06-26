package entities

import (
	"fmt"

	"warehouse.local/core/events"
)

// Article is the aggregate root of the Warehouse BC. It owns its SKU, price and
// inventory levels, and is the ONLY object callers talk to: there is no way to
// reach an InventoryLevel except through an Article. Identity is by ID.
//
// The aggregate records past-tense domain events on a pending list as state
// changes; a later layer drains them via PullEvents. Nothing here publishes.
type Article struct {
	id        string
	sku       SKU
	name      string
	price     Money
	inventory map[string]*InventoryLevel // keyed by location; one level per (article, location)
	pending   []events.DomainEvent
}

// NewArticle is the factory. It fails loud: id and name non-empty, price > 0
// (a zero-amount Money is a valid Money but not a valid Article price). On
// success it records an ArticleCreated fact.
func NewArticle(id, name string, sku SKU, price Money) (*Article, error) {
	if id == "" {
		return nil, fmt.Errorf("article: id must be non-empty")
	}
	if name == "" {
		return nil, fmt.Errorf("article: name must be non-empty")
	}
	if sku.IsZero() {
		return nil, fmt.Errorf("article: sku must be a valid SKU")
	}
	if !price.IsPositive() {
		return nil, fmt.Errorf("article: price must be > 0, got %s", price)
	}
	a := &Article{
		id:        id,
		sku:       sku,
		name:      name,
		price:     price,
		inventory: make(map[string]*InventoryLevel),
	}
	a.record(events.NewArticleCreated(id, sku.String(), name, price.Cents(), price.Currency()))
	return a, nil
}

// ID returns the aggregate identity.
func (a *Article) ID() string { return a.id }

// SKU returns the article code.
func (a *Article) SKU() SKU { return a.sku }

// Name returns the article name.
func (a *Article) Name() string { return a.name }

// Price returns the current price.
func (a *Article) Price() Money { return a.price }

// InventoryAt returns the level for a location and whether it exists. The
// returned pointer is the aggregate's own — callers read it, mutation still
// goes through Article methods.
func (a *Article) InventoryAt(location string) (*InventoryLevel, bool) {
	l, ok := a.inventory[location]
	return l, ok
}

// Locations lists the locations that currently have a level.
func (a *Article) Locations() []string {
	out := make([]string, 0, len(a.inventory))
	for loc := range a.inventory {
		out = append(out, loc)
	}
	return out
}

// ChangePrice sets a new price, keeping the existing currency (a currency change
// is a separate migration flow, not this method). Price must stay > 0. Records a
// PriceChanged fact rather than publishing it.
func (a *Article) ChangePrice(newCents int64) error {
	next, err := NewMoney(newCents, a.price.Currency())
	if err != nil {
		return err
	}
	if !next.IsPositive() {
		return fmt.Errorf("article: price must be > 0, got %s", next)
	}
	old := a.price
	a.price = next
	a.record(events.NewPriceChanged(a.id, old.Cents(), next.Cents(), next.Currency()))
	return nil
}

// AdjustInventory moves stock at a location by delta (creating the level on
// first touch), keeping reserved <= quantity, and records an InventoryAdjusted
// fact.
func (a *Article) AdjustInventory(location string, delta int) error {
	if location == "" {
		return fmt.Errorf("article: location must be non-empty")
	}
	level, ok := a.inventory[location]
	if !ok {
		var err error
		level, err = newInventoryLevel(a.levelID(location), a.id, location, 0, 0)
		if err != nil {
			return err
		}
		a.inventory[location] = level
	}
	if err := level.adjust(delta); err != nil {
		return err
	}
	a.record(events.NewInventoryAdjusted(a.id, location, delta, level.Quantity()))
	return nil
}

// ReserveStock commits qty units at a location (which must already have stock)
// and records a StockReserved fact. Reserved can never exceed quantity.
func (a *Article) ReserveStock(location string, qty int) error {
	level, ok := a.inventory[location]
	if !ok {
		return fmt.Errorf("article: no inventory at location %q to reserve from", location)
	}
	if err := level.reserve(qty); err != nil {
		return err
	}
	a.record(events.NewStockReserved(a.id, location, qty))
	return nil
}

// PullEvents returns the pending events and clears the list. The caller (a later
// layer) is responsible for publishing them.
func (a *Article) PullEvents() []events.DomainEvent {
	drained := a.pending
	a.pending = nil
	return drained
}

// record appends a fact to the pending list.
func (a *Article) record(e events.DomainEvent) {
	a.pending = append(a.pending, e)
}

// levelID builds a deterministic id for a location's inventory level.
func (a *Article) levelID(location string) string {
	return a.id + ":" + location
}
