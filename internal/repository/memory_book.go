package repository

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/Aakash-Gupta101/bookstore-api/internal/model"
	"github.com/Aakash-Gupta101/bookstore-api/internal/service"
)

type MemoryBookRepository struct {
	mu     sync.RWMutex
	books  map[int]model.Book
	nextID int
}

func NewMemoryBookRepository() *MemoryBookRepository {
	return &MemoryBookRepository{books: make(map[int]model.Book), nextID: 1}
}

func (r *MemoryBookRepository) List(ctx context.Context, author string) ([]model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := []model.Book{}
	for _, b := range r.books {
		if author == "" || strings.EqualFold(b.Author, author) {
			result = append(result, b)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (r *MemoryBookRepository) GetByID(ctx context.Context, id int) (model.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	b, ok := r.books[id]
	if !ok {
		return model.Book{}, service.ErrNotFound
	}
	return b, nil
}

func (r *MemoryBookRepository) Create(ctx context.Context, b model.Book) (model.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	b.ID = r.nextID
	r.nextID++
	r.books[b.ID] = b
	return b, nil
}

func (r *MemoryBookRepository) Update(ctx context.Context, b model.Book) (model.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[b.ID]; !ok {
		return model.Book{}, service.ErrNotFound
	}
	r.books[b.ID] = b
	return b, nil
}

func (r *MemoryBookRepository) Delete(ctx context.Context, id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return service.ErrNotFound
	}
	delete(r.books, id)
	return nil
}
