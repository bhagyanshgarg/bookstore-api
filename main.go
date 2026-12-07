package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func newRouter(store *Store) *gin.Engine {
	r := gin.Default()

	// /ping stays outside the group, so RequestTimer does not apply to it.
	r.GET("/ping", func(c *gin.Context) { c.String(200, "pong") })

	h := &bookHandler{store: store}
	v1 := r.Group("/api/v1", RequestTimer())
	{
		v1.GET("/books", h.list)
		v1.GET("/books/:id", h.get)
		v1.POST("/books", h.create)
		v1.PUT("/books/:id", h.update)
		v1.DELETE("/books/:id", h.delete)
	}
	return r
}

func main() {
	if err := newRouter(NewStore()).Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
