package model

// Author owns many books (one-to-many). Books is only filled when the
// repository loads the relation.
type Author struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Books []Book `json:"books,omitempty"`
}
