package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type bookHandler struct {
	store *Store
}

func (h *bookHandler) list(c *gin.Context) {
	c.JSON(http.StatusOK, h.store.List(c.Query("author")))
}

func (h *bookHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	b, found := h.store.Get(id)
	if !found {
		notFound(c)
		return
	}
	c.JSON(http.StatusOK, b)
}

func (h *bookHandler) create(c *gin.Context) {
	var in Book
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, h.store.Create(in))
}

func (h *bookHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in Book
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	b, found := h.store.Update(id, in)
	if !found {
		notFound(c)
		return
	}
	c.JSON(http.StatusOK, b)
}

func (h *bookHandler) delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if !h.store.Delete(id) {
		notFound(c)
		return
	}
	c.Status(http.StatusNoContent)
	c.Writer.WriteHeaderNow() // send headers now so RequestTimer can add its header
}

func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a number"})
		return 0, false
	}
	return id, true
}

func notFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
}
