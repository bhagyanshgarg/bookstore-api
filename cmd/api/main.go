package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/bhagyanshgarg/bookstore-api/internal/handler"
	"github.com/bhagyanshgarg/bookstore-api/internal/repository"
	"github.com/bhagyanshgarg/bookstore-api/internal/service"
)

func main() {
	repo := repository.NewMemoryBookRepository()
	svc := service.NewBookService(repo)
	h := handler.NewBookHandler(svc)

	r := gin.Default()
	h.RegisterRoutes(r)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
