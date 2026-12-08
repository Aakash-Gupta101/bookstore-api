package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type bookHandler struct {
	store *bookStore
}

func validateBook(b Book) error {
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("invalid input: title is required")
	}
	if strings.TrimSpace(b.Author) == "" {
		return errors.New("invalid input: author is required")
	}
	if b.Price < 0 {
		return errors.New("invalid input: price cannot be negative")
	}
	return nil
}

func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
		return 0, false
	}
	return id, true
}

func (h *bookHandler) list(c *gin.Context) {
	c.JSON(http.StatusOK, h.store.list(c.Query("author")))
}

func (h *bookHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	b, found := h.store.get(id)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}
	c.JSON(http.StatusOK, b)
}

func (h *bookHandler) create(c *gin.Context) {
	var b Book
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}
	if err := validateBook(b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, h.store.create(b))
}

func (h *bookHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var b Book
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}
	if err := validateBook(b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, found := h.store.update(id, b)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *bookHandler) delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if !h.store.delete(id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
