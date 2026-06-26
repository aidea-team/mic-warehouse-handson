// Package events holds the Warehouse domain events: past-tense, immutable
// facts the Article aggregate records on a pending list. A later layer (CP5)
// drains and publishes them — nothing here serializes or dispatches.
//
// Design note: events carry primitive fields only (ids, ints, strings), never
// entity types. That keeps the dependency arrow one-way (entities -> events)
// and avoids an import cycle.
package events

import "time"

// DomainEvent is the common contract every Warehouse fact satisfies.
type DomainEvent interface {
	// EventName is the stable, past-tense name of the fact.
	EventName() string
	// OccurredAt is when the fact happened.
	OccurredAt() time.Time
}

// occurredAt is embedded by every concrete event to supply OccurredAt().
type occurredAt struct{ at time.Time }

func (o occurredAt) OccurredAt() time.Time { return o.at }

// ArticleCreated — a new Article entered the catalogue.
type ArticleCreated struct {
	occurredAt
	ArticleID  string
	SKU        string
	Name       string
	PriceCents int64
	Currency   string
}

func NewArticleCreated(articleID, sku, name string, priceCents int64, currency string) ArticleCreated {
	return ArticleCreated{occurredAt{time.Now()}, articleID, sku, name, priceCents, currency}
}

func (ArticleCreated) EventName() string { return "warehouse.article.created" }

// PriceChanged — the Article price moved (currency unchanged by construction).
type PriceChanged struct {
	occurredAt
	ArticleID string
	OldCents  int64
	NewCents  int64
	Currency  string
}

func NewPriceChanged(articleID string, oldCents, newCents int64, currency string) PriceChanged {
	return PriceChanged{occurredAt{time.Now()}, articleID, oldCents, newCents, currency}
}

func (PriceChanged) EventName() string { return "warehouse.article.price_changed" }

// InventoryAdjusted — stock at one location moved by Delta to NewQuantity.
type InventoryAdjusted struct {
	occurredAt
	ArticleID   string
	Location    string
	Delta       int
	NewQuantity int
}

func NewInventoryAdjusted(articleID, location string, delta, newQuantity int) InventoryAdjusted {
	return InventoryAdjusted{occurredAt{time.Now()}, articleID, location, delta, newQuantity}
}

func (InventoryAdjusted) EventName() string { return "warehouse.inventory.adjusted" }

// StockReserved — Quantity units were reserved at one location.
type StockReserved struct {
	occurredAt
	ArticleID string
	Location  string
	Quantity  int
}

func NewStockReserved(articleID, location string, quantity int) StockReserved {
	return StockReserved{occurredAt{time.Now()}, articleID, location, quantity}
}

func (StockReserved) EventName() string { return "warehouse.stock.reserved" }
