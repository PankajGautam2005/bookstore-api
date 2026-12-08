// Package repository contains storage implementations of service.BookRepository.
package repository

import (
	"context"
	"sort"
	"strings"
	"sync"

	"bookstore-api/internal/model"
	"bookstore-api/internal/service"
)

// MemoryBookRepository keeps books in a map guarded by an RWMutex.
// It does not model authors (no relation loading, no author existence check);
// it is a lightweight stand-in for tests. Production uses GormBookRepository.
type MemoryBookRepository struct {
	mu     sync.RWMutex
	books  map[int]model.Book
	nextID int
}

// Compile-time check that the interface is satisfied.
var _ service.BookRepository = (*MemoryBookRepository)(nil)

func NewMemoryBookRepository() *MemoryBookRepository {
	return &MemoryBookRepository{books: make(map[int]model.Book), nextID: 1}
}

func (r *MemoryBookRepository) List(ctx context.Context, author string) ([]model.Book, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]model.Book, 0, len(r.books))
	for _, b := range r.books {
		if author == "" || (b.Author != nil && strings.EqualFold(b.Author.Name, author)) {
			result = append(result, b)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (r *MemoryBookRepository) Get(ctx context.Context, id int) (model.Book, error) {
	if err := ctx.Err(); err != nil {
		return model.Book{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.books[id]
	if !ok {
		return model.Book{}, service.ErrNotFound
	}
	return b, nil
}

func (r *MemoryBookRepository) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := ctx.Err(); err != nil {
		return model.Book{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	b.ID = r.nextID
	r.nextID++
	r.books[b.ID] = b
	return b, nil
}

func (r *MemoryBookRepository) Update(ctx context.Context, id int, b model.Book) (model.Book, error) {
	if err := ctx.Err(); err != nil {
		return model.Book{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return model.Book{}, service.ErrNotFound
	}
	b.ID = id
	r.books[id] = b
	return b, nil
}

func (r *MemoryBookRepository) Delete(ctx context.Context, id int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return service.ErrNotFound
	}
	delete(r.books, id)
	return nil
}
