// Package model holds the domain types shared across layers.
// They are plain structs: no database tags, so services and handlers stay
// independent of the storage technology.
package model

// Book is the resource managed by the API. Author is only filled when the
// repository loads the relation.
type Book struct {
	ID       int     `json:"id"`
	Title    string  `json:"title"`
	Price    float64 `json:"price"`
	AuthorID int     `json:"author_id"`
	Author   *Author `json:"author,omitempty"`
}
