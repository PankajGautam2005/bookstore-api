package repository_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"gorm.io/gorm"

	"bookstore-api/internal/model"
	"bookstore-api/internal/repository"
	"bookstore-api/internal/service"
)

// testDB connects to TEST_DATABASE_URL, or skips the test when it is unset.
// It wipes the tables first, so point it at a throwaway database.
func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping PostgreSQL integration test")
	}
	db, err := repository.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("TRUNCATE books, authors RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatal(err)
	}
	return db
}

func TestGormRepositories(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	authors := repository.NewGormAuthorRepository(db)
	books := repository.NewGormBookRepository(db)

	pike, err := authors.Create(ctx, model.Author{Name: "Rob Pike"})
	if err != nil || pike.ID != 1 {
		t.Fatalf("create author: %+v, %v", pike, err)
	}
	other, _ := authors.Create(ctx, model.Author{Name: "Someone Else"})

	// Book is created with Author preloaded.
	b, err := books.Create(ctx, model.Book{Title: "Go", Price: 10, AuthorID: pike.ID})
	if err != nil || b.Author == nil || b.Author.Name != "Rob Pike" {
		t.Fatalf("create book: %+v, %v", b, err)
	}
	_, _ = books.Create(ctx, model.Book{Title: "Other", AuthorID: other.ID})

	// Unknown author -> ErrInvalidInput.
	if _, err := books.Create(ctx, model.Book{Title: "x", AuthorID: 999}); !errors.Is(err, service.ErrInvalidInput) {
		t.Errorf("unknown author: %v", err)
	}

	// Filter by author name, case-insensitive.
	list, err := books.List(ctx, "rob pike")
	if err != nil || len(list) != 1 || list[0].Title != "Go" || list[0].Author == nil {
		t.Errorf("filter: %+v, %v", list, err)
	}
	if all, _ := books.List(ctx, ""); len(all) != 2 {
		t.Errorf("list all = %d", len(all))
	}

	// Author Get preloads Books.
	got, err := authors.Get(ctx, pike.ID)
	if err != nil || len(got.Books) != 1 || got.Books[0].Title != "Go" {
		t.Errorf("author with books: %+v, %v", got, err)
	}

	// Update allows price 0.
	up, err := books.Update(ctx, b.ID, model.Book{Title: "Go 2", Price: 0, AuthorID: pike.ID})
	if err != nil || up.Title != "Go 2" || up.Price != 0 {
		t.Errorf("update: %+v, %v", up, err)
	}

	// gorm.ErrRecordNotFound -> service.ErrNotFound.
	if _, err := books.Get(ctx, 999); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("get missing: %v", err)
	}
	if err := books.Delete(ctx, 999); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("delete missing: %v", err)
	}
	if _, err := authors.Get(ctx, 999); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("author get missing: %v", err)
	}

	// Cannot delete an author who still has books.
	if err := authors.Delete(ctx, pike.ID); !errors.Is(err, service.ErrConflict) {
		t.Errorf("delete author with books: %v", err)
	}
	if err := books.Delete(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := authors.Delete(ctx, pike.ID); err != nil {
		t.Errorf("delete author without books: %v", err)
	}
}
