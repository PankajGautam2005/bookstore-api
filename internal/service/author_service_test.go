package service_test

import (
	"context"
	"errors"
	"testing"

	"bookstore-api/internal/model"
	"bookstore-api/internal/service"
)

type fakeAuthorRepo struct{ created int }

func (f *fakeAuthorRepo) List(context.Context) ([]model.Author, error)   { return nil, nil }
func (f *fakeAuthorRepo) Get(context.Context, int) (model.Author, error) { return model.Author{}, nil }
func (f *fakeAuthorRepo) Create(_ context.Context, a model.Author) (model.Author, error) {
	f.created++
	return a, nil
}
func (f *fakeAuthorRepo) Update(_ context.Context, _ int, a model.Author) (model.Author, error) {
	return a, nil
}
func (f *fakeAuthorRepo) Delete(context.Context, int) error { return nil }

func TestAuthorCreateValidation(t *testing.T) {
	repo := &fakeAuthorRepo{}
	svc := service.NewAuthorService(repo)
	if _, err := svc.Create(context.Background(), model.Author{Name: "  "}); !errors.Is(err, service.ErrInvalidInput) {
		t.Errorf("err = %v, want ErrInvalidInput", err)
	}
	if repo.created != 0 {
		t.Error("repository must not be called on invalid input")
	}
	a, err := svc.Create(context.Background(), model.Author{Name: " Rob Pike "})
	if err != nil || a.Name != "Rob Pike" {
		t.Errorf("got %+v, %v", a, err)
	}
}
