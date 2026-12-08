package service_test

import (
	"context"
	"errors"
	"testing"

	"bookstore-api/internal/model"
	"bookstore-api/internal/service"
)

// fakeRepo records calls so we can prove invalid input never reaches storage.
type fakeRepo struct {
	created int
	err     error
}

func (f *fakeRepo) List(context.Context, string) ([]model.Book, error) { return nil, f.err }
func (f *fakeRepo) Get(context.Context, int) (model.Book, error)       { return model.Book{}, f.err }
func (f *fakeRepo) Create(_ context.Context, b model.Book) (model.Book, error) {
	f.created++
	return b, f.err
}
func (f *fakeRepo) Update(_ context.Context, _ int, b model.Book) (model.Book, error) {
	return b, f.err
}
func (f *fakeRepo) Delete(context.Context, int) error { return f.err }

func TestCreateValidation(t *testing.T) {
	tests := []struct {
		name string
		in   model.Book
	}{
		{"empty title", model.Book{AuthorID: 1}},
		{"blank title", model.Book{Title: "   ", AuthorID: 1}},
		{"missing author_id", model.Book{Title: "t"}},
		{"negative price", model.Book{Title: "t", AuthorID: 1, Price: -1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{}
			_, err := service.NewBookService(repo).Create(context.Background(), tc.in)
			if !errors.Is(err, service.ErrInvalidInput) {
				t.Errorf("err = %v, want ErrInvalidInput", err)
			}
			if repo.created != 0 {
				t.Error("repository must not be called on invalid input")
			}
		})
	}
}

func TestCreateTrimsInput(t *testing.T) {
	b, err := service.NewBookService(&fakeRepo{}).Create(context.Background(),
		model.Book{Title: "  Go  ", AuthorID: 1})
	if err != nil || b.Title != "Go" {
		t.Errorf("got %+v, %v", b, err)
	}
}

func TestInvalidID(t *testing.T) {
	svc := service.NewBookService(&fakeRepo{})
	if _, err := svc.Get(context.Background(), 0); !errors.Is(err, service.ErrInvalidInput) {
		t.Errorf("Get: %v", err)
	}
	if err := svc.Delete(context.Background(), -1); !errors.Is(err, service.ErrInvalidInput) {
		t.Errorf("Delete: %v", err)
	}
}

func TestRepositoryErrorPropagates(t *testing.T) {
	svc := service.NewBookService(&fakeRepo{err: service.ErrNotFound})
	if _, err := svc.Get(context.Background(), 1); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
