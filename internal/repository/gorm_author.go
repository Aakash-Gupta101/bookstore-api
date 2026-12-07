package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/Aakash-Gupta101/bookstore-api/internal/model"
)

type GormAuthorRepository struct {
	db *gorm.DB
}

func NewGormAuthorRepository(db *gorm.DB) *GormAuthorRepository {
	return &GormAuthorRepository{db: db}
}

func (r *GormAuthorRepository) Create(ctx context.Context, a model.Author) (model.Author, error) {
	if err := r.db.WithContext(ctx).Omit("Books").Create(&a).Error; err != nil {
		return model.Author{}, translateError(err)
	}
	return a, nil
}

func (r *GormAuthorRepository) GetByID(ctx context.Context, id uint) (model.Author, error) {
	var a model.Author
	if err := r.db.WithContext(ctx).Preload("Books").First(&a, id).Error; err != nil {
		return model.Author{}, translateError(err)
	}
	return a, nil
}
