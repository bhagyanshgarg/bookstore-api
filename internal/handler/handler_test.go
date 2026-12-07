package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/bhagyanshgarg/bookstore-api/internal/repository"
	"github.com/bhagyanshgarg/bookstore-api/internal/service"
)

// newRouter wires the layers the same way cmd/api/main.go does.
func newRouter() *gin.Engine {
	r := gin.New()
	NewBookHandler(service.NewBookService(repository.NewMemoryBookRepository())).RegisterRoutes(r)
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
	gin.SetMode(gin.TestMode)
	r := newRouter()
	steps := []struct {
		method, path, body string
		code               int
	}{
		{"POST", "/api/v1/books", `{"title":"Go","author":"Pike","price":10}`, 201},
		{"POST", "/api/v1/books", `{"title":""}`, 400},
		{"GET", "/api/v1/books/1", "", 200},
		{"GET", "/api/v1/books/9", "", 404},
		{"PUT", "/api/v1/books/1", `{"title":"Go 2","author":"Pike","price":12}`, 200},
		{"PUT", "/api/v1/books/9", `{"title":"a","author":"b"}`, 404},
		{"GET", "/api/v1/books?author=Pike", "", 200},
		{"DELETE", "/api/v1/books/1", "", 204},
		{"DELETE", "/api/v1/books/1", "", 404},
	}
	for _, s := range steps {
		if rec := serve(r, s.method, s.path, s.body); rec.Code != s.code {
			t.Errorf("%s %s = %d, want %d", s.method, s.path, rec.Code, s.code)
		}
	}
}

func TestTimerHeaderOnlyInsideGroup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := newRouter()
	if serve(r, "GET", "/api/v1/books", "").Header().Get("X-Response-Time") == "" {
		t.Error("book response missing X-Response-Time")
	}
	if rec := serve(r, "GET", "/ping", ""); rec.Header().Get("X-Response-Time") != "" || rec.Body.String() != "pong" {
		t.Errorf("/ping: header=%q body=%q", rec.Header().Get("X-Response-Time"), rec.Body.String())
	}
}

func TestConcurrentAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := newRouter()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); serve(r, "POST", "/api/v1/books", `{"title":"t","author":"a"}`) }()
		go func() { defer wg.Done(); serve(r, "GET", "/api/v1/books", "") }()
	}
	wg.Wait() // the point of this test is that -race reports nothing
}
