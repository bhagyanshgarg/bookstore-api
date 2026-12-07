package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/bhagyanshgarg/bookstore-api/internal/model"
	"github.com/bhagyanshgarg/bookstore-api/internal/service"
)

type AuthorHandler struct {
	svc *service.AuthorService
}

func NewAuthorHandler(svc *service.AuthorService) *AuthorHandler {
	return &AuthorHandler{svc: svc}
}

func (h *AuthorHandler) register(v1 *gin.RouterGroup) {
	v1.POST("/authors", h.create)
	v1.GET("/authors/:id", h.get)
}

func (h *AuthorHandler) create(c *gin.Context) {
	var in model.Author
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		respondError(c, err, "author")
		return
	}
	c.JSON(http.StatusCreated, a)
}

func (h *AuthorHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	a, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		respondError(c, err, "author")
		return
	}
	c.JSON(http.StatusOK, a)
}
