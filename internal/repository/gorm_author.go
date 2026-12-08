package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"bookstore-api/internal/model"
	"bookstore-api/internal/service"
)

type GormAuthorRepository struct {
	db *gorm.DB
}

var _ service.AuthorRepository = (*GormAuthorRepository)(nil)

func NewGormAuthorRepository(db *gorm.DB) *GormAuthorRepository {
	return &GormAuthorRepository{db: db}
}

func (r *GormAuthorRepository) List(ctx context.Context) ([]model.Author, error) {
	var entities []authorEntity
	if err := r.db.WithContext(ctx).Order("id").Find(&entities).Error; err != nil {
		return nil, fmt.Errorf("list authors: %w", err)
	}
	authors := make([]model.Author, 0, len(entities))
	for _, e := range entities {
		authors = append(authors, e.toModel())
	}
	return authors, nil
}

func (r *GormAuthorRepository) Get(ctx context.Context, id int) (model.Author, error) {
	var e authorEntity
	err := r.db.WithContext(ctx).
		Preload("Books", func(db *gorm.DB) *gorm.DB { return db.Order("books.id") }).
		First(&e, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Author{}, service.ErrNotFound
	}
	if err != nil {
		return model.Author{}, fmt.Errorf("get author: %w", err)
	}
	return e.toModel(), nil
}

func (r *GormAuthorRepository) Create(ctx context.Context, a model.Author) (model.Author, error) {
	e := authorEntity{Name: a.Name}
	if err := r.db.WithContext(ctx).Create(&e).Error; err != nil {
		return model.Author{}, fmt.Errorf("create author: %w", err)
	}
	return e.toModel(), nil
}

func (r *GormAuthorRepository) Update(ctx context.Context, id int, a model.Author) (model.Author, error) {
	res := r.db.WithContext(ctx).Model(&authorEntity{}).Where("id = ?", id).Update("name", a.Name)
	if res.Error != nil {
		return model.Author{}, fmt.Errorf("update author: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return model.Author{}, service.ErrNotFound
	}
	return r.Get(ctx, id)
}

func (r *GormAuthorRepository) Delete(ctx context.Context, id int) error {
	var books int64
	if err := r.db.WithContext(ctx).Model(&bookEntity{}).Where("author_id = ?", id).Count(&books).Error; err != nil {
		return fmt.Errorf("count books: %w", err)
	}
	if books > 0 {
		return fmt.Errorf("%w: author still has %d book(s)", service.ErrConflict, books)
	}
	res := r.db.WithContext(ctx).Delete(&authorEntity{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete author: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return service.ErrNotFound
	}
	return nil
}
