package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Aakash-Gupta101/bookstore-api/internal/model"
)

type AuthorRepository interface {
	Create(ctx context.Context, a model.Author) (model.Author, error)
	GetByID(ctx context.Context, id uint) (model.Author, error)
}

type AuthorService struct {
	repo AuthorRepository
}

func NewAuthorService(repo AuthorRepository) *AuthorService {
	return &AuthorService{repo: repo}
}

func (s *AuthorService) Create(ctx context.Context, a model.Author) (model.Author, error) {
	if strings.TrimSpace(a.Name) == "" {
		return model.Author{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	a.ID = 0
	return s.repo.Create(ctx, a)
}

func (s *AuthorService) Get(ctx context.Context, id uint) (model.Author, error) {
	return s.repo.GetByID(ctx, id)
}
