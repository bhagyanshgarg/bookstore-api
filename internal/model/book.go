// Package model holds the types shared by every layer.
package model

import "gorm.io/gorm"

// Author has many Books.
type Author struct {
	gorm.Model
	Name  string `json:"name"`
	Books []Book `json:"books,omitempty"`
}

// Book belongs to an Author through AuthorID.
type Book struct {
	gorm.Model
	Title    string  `json:"title"`
	Price    float64 `json:"price"`
	AuthorID uint    `json:"author_id"`
	Author   *Author `json:"author,omitempty"`
}
