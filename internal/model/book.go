package model

import "gorm.io/gorm"

type Book struct {
	gorm.Model
	Title    string  `json:"title" gorm:"not null"`
	Price    float64 `json:"price"`
	AuthorID uint    `json:"author_id" gorm:"not null"`
	Author   *Author `json:"author,omitempty"`
}
