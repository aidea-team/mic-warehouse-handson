// Package interfaces holds the persistence ports of the Warehouse BC. The
// implementations (MySQL, dual-write decorator) arrive in a later lesson; this
// package is interface-only.
package interfaces

import (
	"context"
	"errors"

	"warehouse.local/core/entities"
)

// ErrArticleNotFound is returned by lookups when no aggregate matches.
var ErrArticleNotFound = errors.New("article not found")

// ArticleRepository is the single persistence port of the BC. It speaks in
// aggregate-level operations only: an Article is always saved and loaded whole,
// inventory included. There is deliberately NO InventoryRepository — exposing
// inventory directly would let callers mutate it outside the aggregate and break
// the boundary.
type ArticleRepository interface {
	// Save persists the aggregate. It is idempotent for the same state: saving
	// an unchanged Article twice yields the same stored result.
	Save(ctx context.Context, a *entities.Article) error

	// FindByID loads an aggregate by identity, or ErrArticleNotFound.
	FindByID(ctx context.Context, id string) (*entities.Article, error)

	// FindBySKU loads an aggregate by its code, or ErrArticleNotFound.
	FindBySKU(ctx context.Context, sku entities.SKU) (*entities.Article, error)

	// List returns a page of aggregates.
	List(ctx context.Context, limit, offset int) ([]*entities.Article, error)

	// Delete removes an aggregate by identity.
	Delete(ctx context.Context, id string) error
}
