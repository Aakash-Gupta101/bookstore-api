package main

import (
	"log"

	"github.com/Aakash-Gupta101/bookstore-api/internal/handler"
	"github.com/Aakash-Gupta101/bookstore-api/internal/repository"
	"github.com/Aakash-Gupta101/bookstore-api/internal/service"
)

func main() {
	repo := repository.NewMemoryBookRepository()
	books := service.NewBookService(repo)
	bookHandler := handler.NewBookHandler(books)
	r := handler.NewRouter(bookHandler)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
