package handler_test

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"bookstore-api/internal/handler"
	"bookstore-api/internal/model"
	"bookstore-api/internal/repository"
	"bookstore-api/internal/service"
)

// Full-stack test: HTTP -> handler -> service -> GORM -> PostgreSQL.
func TestAuthorsAndBooksEndToEnd(t *testing.T) {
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
	db.Exec("TRUNCATE books, authors RESTART IDENTITY CASCADE")

	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler.NewBookHandler(service.NewBookService(repository.NewGormBookRepository(db))).RegisterRoutes(r)
	handler.NewAuthorHandler(service.NewAuthorService(repository.NewGormAuthorRepository(db))).RegisterRoutes(r)

	if w := do(t, r, "POST", "/api/v1/authors", `{"name":""}`); w.Code != http.StatusBadRequest {
		t.Errorf("blank author = %d", w.Code)
	}
	w := do(t, r, "POST", "/api/v1/authors", `{"name":"Alan Donovan"}`)
	if w.Code != http.StatusCreated || w.Header().Get("X-Response-Time") == "" {
		t.Fatalf("create author: %d %s", w.Code, w.Body)
	}
	if w := do(t, r, "POST", "/api/v1/books", `{"title":"TGPL","author_id":99}`); w.Code != http.StatusBadRequest {
		t.Errorf("book with unknown author = %d", w.Code)
	}
	if w := do(t, r, "POST", "/api/v1/books", `{"title":"TGPL","author_id":1,"price":39.99}`); w.Code != http.StatusCreated ||
		!strings.Contains(w.Body.String(), `"author":{"id":1,"name":"Alan Donovan"}`) {
		t.Errorf("create book: %d %s", w.Code, w.Body)
	}

	var a model.Author
	w = do(t, r, "GET", "/api/v1/authors/1", "")
	_ = json.Unmarshal(w.Body.Bytes(), &a)
	if w.Code != http.StatusOK || len(a.Books) != 1 {
		t.Errorf("author with books: %d %s", w.Code, w.Body)
	}
	var list []model.Book
	w = do(t, r, "GET", "/api/v1/books?author=alan%20donovan", "")
	_ = json.Unmarshal(w.Body.Bytes(), &list)
	if len(list) != 1 {
		t.Errorf("filter: %s", w.Body)
	}
	if w := do(t, r, "DELETE", "/api/v1/authors/1", ""); w.Code != http.StatusConflict {
		t.Errorf("delete author with books = %d", w.Code)
	}
	if w := do(t, r, "GET", "/api/v1/authors/99", ""); w.Code != http.StatusNotFound {
		t.Errorf("missing author = %d", w.Code)
	}
}
