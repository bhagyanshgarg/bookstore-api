package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/bhagyanshgarg/bookstore-api/internal/model"
)

type GormAuthorRepository struct {
	db *gorm.DB
}

func NewGormAuthorRepository(db *gorm.DB) *GormAuthorRepository {
	return &GormAuthorRepository{db: db}
}

func (r *GormAuthorRepository) Create(ctx context.Context, a model.Author) (model.Author, error) {
	a.ID = 0
	a.Books = nil
	if err := r.db.WithContext(ctx).Create(&a).Error; err != nil {
		return model.Author{}, mapError(err)
	}
	return a, nil
}

// Get returns the author with all their books loaded by Preload.
func (r *GormAuthorRepository) Get(ctx context.Context, id uint) (model.Author, error) {
	var a model.Author
	err := r.db.WithContext(ctx).
		Preload("Books", func(db *gorm.DB) *gorm.DB { return db.Order("books.id") }).
		First(&a, id).Error
	return a, mapError(err)
}
