// Package repository holds the PostgreSQL storage implementations.
package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/bhagyanshgarg/bookstore-api/internal/model"
	"github.com/bhagyanshgarg/bookstore-api/internal/service"
)

type GormBookRepository struct {
	db *gorm.DB
}

func NewGormBookRepository(db *gorm.DB) *GormBookRepository {
	return &GormBookRepository{db: db}
}

// List returns books ordered by ID, with their author loaded in one extra
// query (Preload) instead of one query per book. A non-empty author filters
// by the author's name.
func (r *GormBookRepository) List(ctx context.Context, author string) ([]model.Book, error) {
	q := r.db.WithContext(ctx).Preload("Author").Order("books.id")
	if author != "" {
		q = q.Joins("JOIN authors ON authors.id = books.author_id").Where("authors.name = ?", author)
	}
	books := []model.Book{}
	if err := q.Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *GormBookRepository) Get(ctx context.Context, id uint) (model.Book, error) {
	var b model.Book
	err := r.db.WithContext(ctx).Preload("Author").First(&b, id).Error
	return b, mapError(err)
}

func (r *GormBookRepository) Create(ctx context.Context, b model.Book) (model.Book, error) {
	b.ID = 0
	b.Author = nil
	if err := r.db.WithContext(ctx).Create(&b).Error; err != nil {
		return model.Book{}, mapError(err)
	}
	return r.Get(ctx, b.ID)
}

func (r *GormBookRepository) Update(ctx context.Context, id uint, in model.Book) (model.Book, error) {
	var b model.Book
	if err := r.db.WithContext(ctx).First(&b, id).Error; err != nil {
		return model.Book{}, mapError(err)
	}
	b.Title, b.Price, b.AuthorID = in.Title, in.Price, in.AuthorID
	if err := r.db.WithContext(ctx).Save(&b).Error; err != nil {
		return model.Book{}, mapError(err)
	}
	return r.Get(ctx, id)
}

func (r *GormBookRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Book{}, id)
	if res.Error != nil {
		return mapError(res.Error)
	}
	if res.RowsAffected == 0 {
		return service.ErrNotFound
	}
	return nil
}

// mapError translates gorm errors into the service's sentinel errors.
func mapError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return service.ErrNotFound
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return fmt.Errorf("%w: author does not exist", service.ErrInvalidBook)
	default:
		return err
	}
}
