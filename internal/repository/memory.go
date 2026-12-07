// Package repository holds book storage implementations.
package repository

import (
	"context"
	"slices"
	"sync"

	"github.com/bhagyanshgarg/bookstore-api/internal/model"
	"github.com/bhagyanshgarg/bookstore-api/internal/service"
)

// MemoryBookRepository keeps books in memory. Handlers run concurrently, so
// every access to the map goes through the RWMutex.
type MemoryBookRepository struct {
	mu     sync.RWMutex
	books  map[int]model.Book
	nextID int
}

func NewMemoryBookRepository() *MemoryBookRepository {
	return &MemoryBookRepository{books: make(map[int]model.Book), nextID: 1}
}

// List returns all books ordered by ID; a non-empty author filters by exact author.
func (r *MemoryBookRepository) List(_ context.Context, author string) ([]model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]model.Book, 0, len(r.books))
	for _, b := range r.books {
		if author == "" || b.Author == author {
			out = append(out, b)
		}
	}
	slices.SortFunc(out, func(a, b model.Book) int { return a.ID - b.ID })
	return out, nil
}

func (r *MemoryBookRepository) Get(_ context.Context, id int) (model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.books[id]
	if !ok {
		return model.Book{}, service.ErrNotFound
	}
	return b, nil
}

func (r *MemoryBookRepository) Create(_ context.Context, b model.Book) (model.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b.ID = r.nextID
	r.nextID++
	r.books[b.ID] = b
	return b, nil
}

func (r *MemoryBookRepository) Update(_ context.Context, id int, b model.Book) (model.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return model.Book{}, service.ErrNotFound
	}
	b.ID = id
	r.books[id] = b
	return b, nil
}

func (r *MemoryBookRepository) Delete(_ context.Context, id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return service.ErrNotFound
	}
	delete(r.books, id)
	return nil
}
