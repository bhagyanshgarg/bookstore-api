package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/bhagyanshgarg/bookstore-api/internal/database"
	"github.com/bhagyanshgarg/bookstore-api/internal/handler"
	"github.com/bhagyanshgarg/bookstore-api/internal/repository"
	"github.com/bhagyanshgarg/bookstore-api/internal/service"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = database.DefaultDSN
	}

	db, err := database.Connect(dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}
	log.Println("connected to PostgreSQL")

	bookHandler := handler.NewBookHandler(service.NewBookService(repository.NewGormBookRepository(db)))
	authorHandler := handler.NewAuthorHandler(service.NewAuthorService(repository.NewGormAuthorRepository(db)))

	r := gin.Default()
	handler.RegisterRoutes(r, bookHandler, authorHandler)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
