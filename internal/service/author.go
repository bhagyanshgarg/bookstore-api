package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhagyanshgarg/bookstore-api/internal/model"
)

// AuthorRepository is what the service needs from author storage.
type AuthorRepository interface {
	Create(ctx context.Context, a model.Author) (model.Author, error)
	Get(ctx context.Context, id uint) (model.Author, error) // includes the author's books
}

type AuthorService struct {
	repo AuthorRepository
}

func NewAuthorService(repo AuthorRepository) *AuthorService {
	return &AuthorService{repo: repo}
}

func (s *AuthorService) Create(ctx context.Context, a model.Author) (model.Author, error) {
	if strings.TrimSpace(a.Name) == "" {
		return model.Author{}, fmt.Errorf("%w: name is required", ErrInvalidAuthor)
	}
	return s.repo.Create(ctx, a)
}

func (s *AuthorService) Get(ctx context.Context, id uint) (model.Author, error) {
	return s.repo.Get(ctx, id)
}
