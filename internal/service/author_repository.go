package service

import (
	"context"

	"bookstore-api/internal/model"
)

// AuthorRepository must return ErrNotFound for missing authors and
// ErrConflict when deleting an author who still has books.
type AuthorRepository interface {
	List(ctx context.Context) ([]model.Author, error)
	// Get returns the author with their books loaded.
	Get(ctx context.Context, id int) (model.Author, error)
	Create(ctx context.Context, a model.Author) (model.Author, error)
	Update(ctx context.Context, id int, a model.Author) (model.Author, error)
	Delete(ctx context.Context, id int) error
}
