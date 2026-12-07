package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Aakash-Gupta101/bookstore-api/internal/model"
	"github.com/Aakash-Gupta101/bookstore-api/internal/service"
)

type AuthorHandler struct {
	service *service.AuthorService
}

func NewAuthorHandler(s *service.AuthorService) *AuthorHandler {
	return &AuthorHandler{service: s}
}

func (h *AuthorHandler) Create(c *gin.Context) {
	var a model.Author
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}

	created, err := h.service.Create(c.Request.Context(), a)
	if err != nil {
		writeError(c, err, "author")
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *AuthorHandler) Get(c *gin.Context) {
	id, ok := parseID(c, "author")
	if !ok {
		return
	}

	a, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err, "author")
		return
	}
	c.JSON(http.StatusOK, a)
}
