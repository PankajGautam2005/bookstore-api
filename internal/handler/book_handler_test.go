package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"bookstore-api/internal/handler"
	"bookstore-api/internal/model"
	"bookstore-api/internal/repository"
	"bookstore-api/internal/service"
)

func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewBookHandler(service.NewBookService(repository.NewMemoryBookRepository()))
	r := gin.New()
	h.RegisterRoutes(r)
	return r
}

func do(t *testing.T, r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestPingHasNoTimerHeader(t *testing.T) {
	w := do(t, newRouter(), "GET", "/ping", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	if w.Header().Get("X-Response-Time") != "" {
		t.Error("/ping must not have X-Response-Time")
	}
}

func TestCRUDFlow(t *testing.T) {
	r := newRouter()

	w := do(t, r, "POST", "/api/v1/books", `{"title":"Go","author_id":1,"price":10}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status = %d", w.Code)
	}
	if w.Header().Get("X-Response-Time") == "" {
		t.Error("missing X-Response-Time on /api/v1")
	}
	var created model.Book
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID != 1 {
		t.Fatalf("bad create body: %s", w.Body)
	}
	do(t, r, "POST", "/api/v1/books", `{"title":"C","author_id":2}`)

	if w := do(t, r, "GET", "/api/v1/books/1", ""); w.Code != http.StatusOK {
		t.Errorf("get status = %d", w.Code)
	}

	var list []model.Book
	w = do(t, r, "GET", "/api/v1/books", "")
	_ = json.Unmarshal(w.Body.Bytes(), &list)
	if len(list) != 2 {
		t.Errorf("list len = %d", len(list))
	}

	w = do(t, r, "PUT", "/api/v1/books/1", `{"title":"Go 2","author_id":1,"price":20}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"Go 2"`) {
		t.Errorf("update: %d %s", w.Code, w.Body)
	}

	if w := do(t, r, "DELETE", "/api/v1/books/1", ""); w.Code != http.StatusNoContent {
		t.Errorf("delete status = %d", w.Code)
	}
	if w := do(t, r, "GET", "/api/v1/books/1", ""); w.Code != http.StatusNotFound {
		t.Errorf("get after delete = %d", w.Code)
	}
}

func TestErrors(t *testing.T) {
	r := newRouter()
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"bad id", "GET", "/api/v1/books/abc", "", 400},
		{"missing", "GET", "/api/v1/books/99", "", 404},
		{"create invalid json", "POST", "/api/v1/books", `{`, 400},
		{"create missing title", "POST", "/api/v1/books", `{"author_id":1}`, 400},
		{"create missing author_id", "POST", "/api/v1/books", `{"title":"t"}`, 400},
		{"create negative price", "POST", "/api/v1/books", `{"title":"t","author_id":1,"price":-1}`, 400},
		{"update missing", "PUT", "/api/v1/books/99", `{"title":"t","author_id":1}`, 404},
		{"update bad body", "PUT", "/api/v1/books/1", `{}`, 400},
		{"delete missing", "DELETE", "/api/v1/books/99", "", 404},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if w := do(t, r, tc.method, tc.path, tc.body); w.Code != tc.want {
				t.Errorf("status = %d, want %d (%s)", w.Code, tc.want, w.Body)
			}
		})
	}
}

func TestEmptyListIsJSONArray(t *testing.T) {
	w := do(t, newRouter(), "GET", "/api/v1/books", "")
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Errorf("body = %s", w.Body)
	}
}
