package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/Aakash-Gupta101/bookstore-api/internal/config"
	"github.com/Aakash-Gupta101/bookstore-api/internal/database"
	"github.com/Aakash-Gupta101/bookstore-api/internal/handler"
	"github.com/Aakash-Gupta101/bookstore-api/internal/model"
	"github.com/Aakash-Gupta101/bookstore-api/internal/repository"
	"github.com/Aakash-Gupta101/bookstore-api/internal/service"
)

func main() {
	godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	log.Println("connected to PostgreSQL")

	if err := db.AutoMigrate(&model.Author{}, &model.Book{}); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	bookRepo := repository.NewGormBookRepository(db)
	authorRepo := repository.NewGormAuthorRepository(db)

	bookService := service.NewBookService(bookRepo)
	authorService := service.NewAuthorService(authorRepo)

	bookHandler := handler.NewBookHandler(bookService)
	authorHandler := handler.NewAuthorHandler(authorService)

	r := handler.NewRouter(bookHandler, authorHandler)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
