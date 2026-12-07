package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/bhagyanshgarg/bookstore-api/internal/config"
	"github.com/bhagyanshgarg/bookstore-api/internal/database"
	"github.com/bhagyanshgarg/bookstore-api/internal/repository"
	"github.com/bhagyanshgarg/bookstore-api/internal/service"
)

// newRouter wires the layers like cmd/api/main.go and starts from empty tables.
// These tests need PostgreSQL: set TEST_DATABASE_URL, or they are skipped.
func newRouter(t *testing.T) *gin.Engine {
	t.Helper()
	dsn := config.TestDatabaseURL()
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("TRUNCATE books, authors RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(r,
		NewBookHandler(service.NewBookService(repository.NewGormBookRepository(db))),
		NewAuthorHandler(service.NewAuthorService(repository.NewGormAuthorRepository(db))))
	return r
}

func serve(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestCRUDStatusCodes(t *testing.T) {
	r := newRouter(t)
	steps := []struct {
		method, path, body string
		code               int
	}{
		{"POST", "/api/v1/authors", `{"name":"Pike"}`, 201},
		{"POST", "/api/v1/authors", `{"name":""}`, 400},
		{"POST", "/api/v1/books", `{"title":"Go","author_id":1,"price":10}`, 201},
		{"POST", "/api/v1/books", `{"title":""}`, 400},
		{"POST", "/api/v1/books", `{"title":"Ghost","author_id":99}`, 400}, // unknown author
		{"GET", "/api/v1/books/1", "", 200},
		{"GET", "/api/v1/books/9", "", 404},
		{"GET", "/api/v1/books/x", "", 400},
		{"PUT", "/api/v1/books/1", `{"title":"Go 2","author_id":1,"price":12}`, 200},
		{"PUT", "/api/v1/books/9", `{"title":"a","author_id":1}`, 404},
		{"GET", "/api/v1/books?author=Pike", "", 200},
		{"GET", "/api/v1/authors/1", "", 200},
		{"GET", "/api/v1/authors/9", "", 404},
		{"DELETE", "/api/v1/books/1", "", 204},
		{"DELETE", "/api/v1/books/1", "", 404},
	}
	for _, s := range steps {
		if rec := serve(r, s.method, s.path, s.body); rec.Code != s.code {
			t.Errorf("%s %s = %d, want %d (%s)", s.method, s.path, rec.Code, s.code, rec.Body.String())
		}
	}
}

func TestPreload(t *testing.T) {
	r := newRouter(t)
	serve(r, "POST", "/api/v1/authors", `{"name":"Pike"}`)
	serve(r, "POST", "/api/v1/books", `{"title":"Go","author_id":1}`)
	serve(r, "POST", "/api/v1/books", `{"title":"Plan 9","author_id":1}`)

	var author struct {
		Name  string
		Books []struct{ Title string }
	}
	rec := serve(r, "GET", "/api/v1/authors/1", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &author); err != nil || len(author.Books) != 2 {
		t.Errorf("author = %+v, err = %v", author, err)
	}

	var book struct{ Author struct{ Name string } }
	rec = serve(r, "GET", "/api/v1/books/1", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &book); err != nil || book.Author.Name != "Pike" {
		t.Errorf("book = %+v, err = %v", book, err)
	}
}

func TestTimerHeaderOnlyInsideGroup(t *testing.T) {
	r := newRouter(t)
	if serve(r, "GET", "/api/v1/books", "").Header().Get("X-Response-Time") == "" {
		t.Error("book response missing X-Response-Time")
	}
	if rec := serve(r, "GET", "/ping", ""); rec.Header().Get("X-Response-Time") != "" || rec.Body.String() != "pong" {
		t.Errorf("/ping: header=%q body=%q", rec.Header().Get("X-Response-Time"), rec.Body.String())
	}
}

func TestConcurrentAccess(t *testing.T) {
	r := newRouter(t)
	serve(r, "POST", "/api/v1/authors", `{"name":"A"}`)
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); serve(r, "POST", "/api/v1/books", `{"title":"t","author_id":1}`) }()
		go func() { defer wg.Done(); serve(r, "GET", "/api/v1/books", "") }()
	}
	wg.Wait()
}
