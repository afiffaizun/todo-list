package main

import (
	"log"
	"todo-list/internal/models"
	"todo-list/internal/handlers"
	"todo-list/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	database.ConnectDB()

	// Migrate the schema
	database.DB.AutoMigrate(&models.Todo{})

	r := gin.Default()

	// Routes
	r.GET("/todos", handlers.GetTodos)
	r.POST("/todos", handlers.CreateTodo)
	r.GET("/todos/:id", handlers.GetTodo)
	r.PUT("/todos/:id", handlers.UpdateTodo)
	r.DELETE("/todos/:id", handlers.DeleteTodo)

	log.Println("Server executing on port 8080")
	r.Run(":8080")
}
