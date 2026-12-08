// Package service contains business rules and orchestrates repositories.
package service

import (
	"context"
	"fmt"
	"strings"

	"bookstore-api/internal/model"
)

// BookService applies business validation before touching storage.
type BookService struct {
	repo BookRepository
}

func NewBookService(repo BookRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) List(ctx context.Context, author string) ([]model.Book, error) {
	return s.repo.List(ctx, strings.TrimSpace(author))
}

func (s *BookService) Get(ctx context.Context, id int) (model.Book, error) {
	if id <= 0 {
		return model.Book{}, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Get(ctx, id)
}

func (s *BookService) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := validate(&b); err != nil {
		return model.Book{}, err
	}
	return s.repo.Create(ctx, b)
}

func (s *BookService) Update(ctx context.Context, id int, b model.Book) (model.Book, error) {
	if id <= 0 {
		return model.Book{}, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := validate(&b); err != nil {
		return model.Book{}, err
	}
	return s.repo.Update(ctx, id, b)
}

func (s *BookService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

// validate trims text fields in place and checks the business rules.
func validate(b *model.Book) error {
	b.Title = strings.TrimSpace(b.Title)
	switch {
	case b.Title == "":
		return fmt.Errorf("%w: title is required", ErrInvalidInput)
	case b.AuthorID <= 0:
		return fmt.Errorf("%w: author_id is required", ErrInvalidInput)
	case b.Price < 0:
		return fmt.Errorf("%w: price must not be negative", ErrInvalidInput)
	}
	return nil
}
