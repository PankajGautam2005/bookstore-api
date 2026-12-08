package service

import (
	"context"

	"bookstore-api/internal/model"
)

// BookRepository is defined where it is consumed (the service), so storage
// implementations depend on the service package, not the other way around.
// Implementations must return ErrNotFound when a book does not exist.
type BookRepository interface {
	List(ctx context.Context, author string) ([]model.Book, error)
	Get(ctx context.Context, id int) (model.Book, error)
	Create(ctx context.Context, book model.Book) (model.Book, error)
	Update(ctx context.Context, id int, book model.Book) (model.Book, error)
	Delete(ctx context.Context, id int) error
}
