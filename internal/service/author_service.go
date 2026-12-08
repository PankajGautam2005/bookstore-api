package service

import (
	"context"
	"fmt"
	"strings"

	"bookstore-api/internal/model"
)

type AuthorService struct {
	repo AuthorRepository
}

func NewAuthorService(repo AuthorRepository) *AuthorService {
	return &AuthorService{repo: repo}
}

func (s *AuthorService) List(ctx context.Context) ([]model.Author, error) {
	return s.repo.List(ctx)
}

func (s *AuthorService) Get(ctx context.Context, id int) (model.Author, error) {
	if id <= 0 {
		return model.Author{}, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Get(ctx, id)
}

func (s *AuthorService) Create(ctx context.Context, a model.Author) (model.Author, error) {
	if err := validateAuthor(&a); err != nil {
		return model.Author{}, err
	}
	return s.repo.Create(ctx, a)
}

func (s *AuthorService) Update(ctx context.Context, id int, a model.Author) (model.Author, error) {
	if id <= 0 {
		return model.Author{}, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := validateAuthor(&a); err != nil {
		return model.Author{}, err
	}
	return s.repo.Update(ctx, id, a)
}

func (s *AuthorService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func validateAuthor(a *model.Author) error {
	a.Name = strings.TrimSpace(a.Name)
	if a.Name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	return nil
}
