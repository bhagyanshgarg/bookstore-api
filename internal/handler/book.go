// Package handler turns HTTP requests into service calls and results into responses.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/bhagyanshgarg/bookstore-api/internal/model"
	"github.com/bhagyanshgarg/bookstore-api/internal/service"
)

type BookHandler struct {
	svc *service.BookService
}

func NewBookHandler(svc *service.BookService) *BookHandler {
	return &BookHandler{svc: svc}
}

// RegisterRoutes adds /ping and the /api/v1 book and author routes to r.
func RegisterRoutes(r *gin.Engine, books *BookHandler, authors *AuthorHandler) {
	// /ping stays outside the group, so RequestTimer does not apply to it.
	r.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })

	v1 := r.Group("/api/v1", RequestTimer())
	books.register(v1)
	authors.register(v1)
}

func (h *BookHandler) register(v1 *gin.RouterGroup) {
	v1.GET("/books", h.list)
	v1.GET("/books/:id", h.get)
	v1.POST("/books", h.create)
	v1.PUT("/books/:id", h.update)
	v1.DELETE("/books/:id", h.delete)
}

func (h *BookHandler) list(c *gin.Context) {
	books, err := h.svc.List(c.Request.Context(), c.Query("author"))
	if err != nil {
		respondError(c, err, "book")
		return
	}
	c.JSON(http.StatusOK, books)
}

func (h *BookHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	b, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		respondError(c, err, "book")
		return
	}
	c.JSON(http.StatusOK, b)
}

func (h *BookHandler) create(c *gin.Context) {
	var in model.Book
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	b, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		respondError(c, err, "book")
		return
	}
	c.JSON(http.StatusCreated, b)
}

func (h *BookHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in model.Book
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	b, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		respondError(c, err, "book")
		return
	}
	c.JSON(http.StatusOK, b)
}

func (h *BookHandler) delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err, "book")
		return
	}
	c.Status(http.StatusNoContent)
	c.Writer.WriteHeaderNow() // send headers now so RequestTimer can add its header
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a number"})
		return 0, false
	}
	return uint(id), true
}

// respondError maps the service's sentinel errors to HTTP status codes;
// what names the resource in the 404 message.
func respondError(c *gin.Context, err error, what string) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": what + " not found"})
	case errors.Is(err, service.ErrInvalidBook), errors.Is(err, service.ErrInvalidAuthor):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
