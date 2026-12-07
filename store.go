package main

import (
	"sort"
	"strings"
	"sync"
)

type Book struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Author string  `json:"author"`
	Price  float64 `json:"price"`
}

type bookStore struct {
	mu     sync.RWMutex
	books  map[int]Book
	nextID int
}

func newBookStore() *bookStore {
	return &bookStore{books: make(map[int]Book), nextID: 1}
}

func (s *bookStore) list(author string) []Book {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := []Book{}
	for _, b := range s.books {
		if author == "" || strings.EqualFold(b.Author, author) {
			result = append(result, b)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (s *bookStore) get(id int) (Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b, ok := s.books[id]
	return b, ok
}

func (s *bookStore) create(b Book) Book {
	s.mu.Lock()
	defer s.mu.Unlock()

	b.ID = s.nextID
	s.nextID++
	s.books[b.ID] = b
	return b
}

func (s *bookStore) update(id int, b Book) (Book, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.books[id]; !ok {
		return Book{}, false
	}
	b.ID = id
	s.books[id] = b
	return b, true
}

func (s *bookStore) delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.books[id]; !ok {
		return false
	}
	delete(s.books, id)
	return true
}
