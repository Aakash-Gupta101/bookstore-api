package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/Aakash-Gupta101/bookstore-api/internal/model"
	"github.com/Aakash-Gupta101/bookstore-api/internal/service"
)

type GormBookRepository struct {
	db *gorm.DB
}

func NewGormBookRepository(db *gorm.DB) *GormBookRepository {
	return &GormBookRepository{db: db}
}

func (r *GormBookRepository) List(ctx context.Context, author string) ([]model.Book, error) {
	books := []model.Book{}
	query := r.db.WithContext(ctx).Preload("Author").Order("books.id")
	if author != "" {
		query = query.Joins("JOIN authors ON authors.id = books.author_id").
			Where("LOWER(authors.name) = LOWER(?)", author)
	}
	if err := query.Find(&books).Error; err != nil {
		return nil, translateError(err)
	}
	return books, nil
}

func (r *GormBookRepository) GetByID(ctx context.Context, id uint) (model.Book, error) {
	var b model.Book
	if err := r.db.WithContext(ctx).Preload("Author").First(&b, id).Error; err != nil {
		return model.Book{}, translateError(err)
	}
	return b, nil
}

func (r *GormBookRepository) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := r.db.WithContext(ctx).Omit("Author").Create(&b).Error; err != nil {
		return model.Book{}, translateError(err)
	}
	return r.GetByID(ctx, b.ID)
}

func (r *GormBookRepository) Update(ctx context.Context, b model.Book) (model.Book, error) {
	result := r.db.WithContext(ctx).Model(&model.Book{}).Where("id = ?", b.ID).Updates(map[string]any{
		"title":     b.Title,
		"price":     b.Price,
		"author_id": b.AuthorID,
	})
	if result.Error != nil {
		return model.Book{}, translateError(result.Error)
	}
	if result.RowsAffected == 0 {
		return model.Book{}, service.ErrNotFound
	}
	return r.GetByID(ctx, b.ID)
}

func (r *GormBookRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&model.Book{}, id)
	if result.Error != nil {
		return translateError(result.Error)
	}
	if result.RowsAffected == 0 {
		return service.ErrNotFound
	}
	return nil
}
