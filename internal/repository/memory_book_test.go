package repository_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"bookstore-api/internal/model"
	"bookstore-api/internal/repository"
	"bookstore-api/internal/service"
)

func TestNotFound(t *testing.T) {
	r := repository.NewMemoryBookRepository()
	ctx := context.Background()
	if _, err := r.Get(ctx, 1); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Get: %v", err)
	}
	if _, err := r.Update(ctx, 1, model.Book{}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Update: %v", err)
	}
	if err := r.Delete(ctx, 1); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Delete: %v", err)
	}
}

func TestCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := repository.NewMemoryBookRepository().List(ctx, ""); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

// Run with -race to prove the RWMutex protects the map.
func TestConcurrentCreates(t *testing.T) {
	r := repository.NewMemoryBookRepository()
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = r.Create(ctx, model.Book{Title: "t", AuthorID: 1})
			_, _ = r.List(ctx, "")
		}()
	}
	wg.Wait()
	if books, _ := r.List(ctx, ""); len(books) != 50 {
		t.Errorf("len = %d, want 50", len(books))
	}
}
