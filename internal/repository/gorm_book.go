package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"bookstore-api/internal/model"
	"bookstore-api/internal/service"
)

type GormBookRepository struct {
	db *gorm.DB
}

var _ service.BookRepository = (*GormBookRepository)(nil)

func NewGormBookRepository(db *gorm.DB) *GormBookRepository {
	return &GormBookRepository{db: db}
}

func (r *GormBookRepository) List(ctx context.Context, author string) ([]model.Book, error) {
	q := r.db.WithContext(ctx).Preload("Author").Order("books.id")
	if author != "" {
		q = q.Joins("JOIN authors ON authors.id = books.author_id AND authors.deleted_at IS NULL").
			Where("LOWER(authors.name) = LOWER(?)", author)
	}
	var entities []bookEntity
	if err := q.Find(&entities).Error; err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	books := make([]model.Book, 0, len(entities))
	for _, e := range entities {
		books = append(books, e.toModel())
	}
	return books, nil
}

func (r *GormBookRepository) Get(ctx context.Context, id int) (model.Book, error) {
	var e bookEntity
	err := r.db.WithContext(ctx).Preload("Author").First(&e, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Book{}, service.ErrNotFound
	}
	if err != nil {
		return model.Book{}, fmt.Errorf("get book: %w", err)
	}
	return e.toModel(), nil
}

func (r *GormBookRepository) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := r.requireAuthor(ctx, b.AuthorID); err != nil {
		return model.Book{}, err
	}
	e := bookEntity{Title: b.Title, Price: b.Price, AuthorID: uint(b.AuthorID)}
	if err := r.db.WithContext(ctx).Create(&e).Error; err != nil {
		return model.Book{}, fmt.Errorf("create book: %w", err)
	}
	return r.Get(ctx, int(e.ID)) // reload so Author is populated
}

func (r *GormBookRepository) Update(ctx context.Context, id int, b model.Book) (model.Book, error) {
	if _, err := r.Get(ctx, id); err != nil {
		return model.Book{}, err
	}
	if err := r.requireAuthor(ctx, b.AuthorID); err != nil {
		return model.Book{}, err
	}
	// A map updates zero values too (e.g. price 0); a struct would skip them.
	err := r.db.WithContext(ctx).Model(&bookEntity{}).Where("id = ?", id).
		Updates(map[string]any{"title": b.Title, "price": b.Price, "author_id": b.AuthorID}).Error
	if err != nil {
		return model.Book{}, fmt.Errorf("update book: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *GormBookRepository) Delete(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Delete(&bookEntity{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete book: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return service.ErrNotFound
	}
	return nil
}

// requireAuthor turns a missing author into a client error instead of a
// database foreign-key failure.
func (r *GormBookRepository) requireAuthor(ctx context.Context, authorID int) error {
	var n int64
	if err := r.db.WithContext(ctx).Model(&authorEntity{}).Where("id = ?", authorID).Count(&n).Error; err != nil {
		return fmt.Errorf("check author: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("%w: author %d does not exist", service.ErrInvalidInput, authorID)
	}
	return nil
}
