package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(books *BookHandler, authors *AuthorHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	v1 := r.Group("/api/v1")
	v1.Use(RequestTimer())
	v1.GET("/books", books.List)
	v1.GET("/books/:id", books.Get)
	v1.POST("/books", books.Create)
	v1.PUT("/books/:id", books.Update)
	v1.DELETE("/books/:id", books.Delete)
	v1.POST("/authors", authors.Create)
	v1.GET("/authors/:id", authors.Get)

	return r
}
