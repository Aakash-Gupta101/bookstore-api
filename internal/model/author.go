package model

import "gorm.io/gorm"

type Author struct {
	gorm.Model
	Name  string `json:"name" gorm:"not null"`
	Books []Book `json:"books,omitempty"`
}
