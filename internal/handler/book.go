package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Aakash-Gupta101/bookstore-api/internal/model"
	"github.com/Aakash-Gupta101/bookstore-api/internal/service"
)

type BookHandler struct {
	service *service.BookService
}

func NewBookHandler(s *service.BookService) *BookHandler {
	return &BookHandler{service: s}
}

func (h *BookHandler) List(c *gin.Context) {
	books, err := h.service.List(c.Request.Context(), c.Query("author"))
	if err != nil {
		writeError(c, err, "book")
		return
	}
	c.JSON(http.StatusOK, books)
}

func (h *BookHandler) Get(c *gin.Context) {
	id, ok := parseID(c, "book")
	if !ok {
		return
	}

	b, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err, "book")
		return
	}
	c.JSON(http.StatusOK, b)
}

func (h *BookHandler) Create(c *gin.Context) {
	var b model.Book
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}

	created, err := h.service.Create(c.Request.Context(), b)
	if err != nil {
		writeError(c, err, "book")
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *BookHandler) Update(c *gin.Context) {
	id, ok := parseID(c, "book")
	if !ok {
		return
	}

	var b model.Book
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}

	updated, err := h.service.Update(c.Request.Context(), id, b)
	if err != nil {
		writeError(c, err, "book")
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *BookHandler) Delete(c *gin.Context) {
	id, ok := parseID(c, "book")
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err, "book")
		return
	}
	c.Status(http.StatusNoContent)
}
