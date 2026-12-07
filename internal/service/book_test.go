package service

import (
	"context"
	"errors"
	"testing"

	"github.com/bhagyanshgarg/bookstore-api/internal/model"
)

// fakeRepo is a stand-in storage: the service only needs the interface.
type fakeRepo struct{ created int }

func (f *fakeRepo) List(context.Context, string) ([]model.Book, error) { return nil, nil }
func (f *fakeRepo) Get(context.Context, int) (model.Book, error) {
	return model.Book{}, ErrNotFound
}
func (f *fakeRepo) Create(_ context.Context, b model.Book) (model.Book, error) {
	f.created++
	return b, nil
}
func (f *fakeRepo) Update(context.Context, int, model.Book) (model.Book, error) {
	return model.Book{}, ErrNotFound
}
func (f *fakeRepo) Delete(context.Context, int) error { return ErrNotFound }

func TestCreateValidation(t *testing.T) {
	tests := []struct {
		name    string
		book    model.Book
		wantErr bool
	}{
		{"valid", model.Book{Title: "Go", Author: "Pike", Price: 10}, false},
		{"zero price is fine", model.Book{Title: "Free", Author: "A"}, false},
		{"missing title", model.Book{Author: "Pike"}, true},
		{"blank author", model.Book{Title: "Go", Author: "  "}, true},
		{"negative price", model.Book{Title: "Go", Author: "Pike", Price: -1}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{}
			_, err := NewBookService(repo).Create(context.Background(), tc.book)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidBook) || repo.created != 0 {
					t.Errorf("err = %v, created = %d", err, repo.created)
				}
			} else if err != nil || repo.created != 1 {
				t.Errorf("err = %v, created = %d", err, repo.created)
			}
		})
	}
}

func TestNotFoundPassesThrough(t *testing.T) {
	s := NewBookService(&fakeRepo{})
	if _, err := s.Get(context.Background(), 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}
