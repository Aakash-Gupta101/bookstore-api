package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	h := &bookHandler{store: newBookStore()}
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	v1 := r.Group("/api/v1")
	v1.Use(RequestTimer())
	v1.GET("/books", h.list)
	v1.GET("/books/:id", h.get)
	v1.POST("/books", h.create)
	v1.PUT("/books/:id", h.update)
	v1.DELETE("/books/:id", h.delete)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
