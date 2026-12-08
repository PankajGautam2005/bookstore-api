package repository

import (
	"gorm.io/gorm"

	"bookstore-api/internal/model"
)

// GORM entities live here, not in model, so the rest of the app never
// imports GORM. gorm.Model adds ID, CreatedAt, UpdatedAt and DeletedAt
// (soft delete).

type authorEntity struct {
	gorm.Model
	Name  string       `gorm:"size:255;not null"`
	Books []bookEntity `gorm:"foreignKey:AuthorID"` // has many
}

func (authorEntity) TableName() string { return "authors" }

type bookEntity struct {
	gorm.Model
	Title    string `gorm:"size:255;not null"`
	Price    float64
	AuthorID uint          `gorm:"not null;index"`
	Author   *authorEntity `gorm:"foreignKey:AuthorID"` // belongs to
}

func (bookEntity) TableName() string { return "books" }

// Mapping between entities and domain models.

func (e bookEntity) toModel() model.Book {
	b := model.Book{
		ID:       int(e.ID),
		Title:    e.Title,
		Price:    e.Price,
		AuthorID: int(e.AuthorID),
	}
	if e.Author != nil {
		a := model.Author{ID: int(e.Author.ID), Name: e.Author.Name}
		b.Author = &a
	}
	return b
}

func (e authorEntity) toModel() model.Author {
	a := model.Author{ID: int(e.ID), Name: e.Name}
	for _, be := range e.Books {
		a.Books = append(a.Books, be.toModel())
	}
	return a
}
