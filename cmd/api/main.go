package main

import (
	"log"
	"os"

	// "github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	// "github.com/shinozakijo/task-management/internal/handler"
	// "github.com/shinozakijo/task-management/internal/middleware"
	"github.com/shinozakijo/task-management/internal/repository"
	// "github.com/shinozakijo/task-management/internal/service"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found, relying on environment variables" )
	}
	// Database connection
	db, err := repository.NewPostgresPool(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
}
