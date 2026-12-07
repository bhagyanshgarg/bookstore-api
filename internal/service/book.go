// Package service holds the business rules for books.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bhagyanshgarg/bookstore-api/internal/model"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrInvalidBook = errors.New("invalid book")
)

// BookRepository is what the service needs from storage. Any database can
// satisfy it; the service never names a concrete implementation.
type BookRepository interface {
	List(ctx context.Context, author string) ([]model.Book, error)
	Get(ctx context.Context, id int) (model.Book, error)
	Create(ctx context.Context, b model.Book) (model.Book, error)
	Update(ctx context.Context, id int, b model.Book) (model.Book, error)
	Delete(ctx context.Context, id int) error
}

type BookService struct {
	repo BookRepository
}

func NewBookService(repo BookRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) List(ctx context.Context, author string) ([]model.Book, error) {
	return s.repo.List(ctx, author)
}

func (s *BookService) Get(ctx context.Context, id int) (model.Book, error) {
	return s.repo.Get(ctx, id)
}

func (s *BookService) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := validate(b); err != nil {
		return model.Book{}, err
	}
	return s.repo.Create(ctx, b)
}

func (s *BookService) Update(ctx context.Context, id int, b model.Book) (model.Book, error) {
	if err := validate(b); err != nil {
		return model.Book{}, err
	}
	return s.repo.Update(ctx, id, b)
}

func (s *BookService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

// validate holds the rules for a book: title and author required, price not negative.
func validate(b model.Book) error {
	switch {
	case strings.TrimSpace(b.Title) == "":
		return fmt.Errorf("%w: title is required", ErrInvalidBook)
	case strings.TrimSpace(b.Author) == "":
		return fmt.Errorf("%w: author is required", ErrInvalidBook)
	case b.Price < 0:
		return fmt.Errorf("%w: price cannot be negative", ErrInvalidBook)
	}
	return nil
}
