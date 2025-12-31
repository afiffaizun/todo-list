package handlers

import (
	"net/http"
	"todo-list/internal/models"
	"todo-list/pkg/database"

	"github.com/gin-gonic/gin"
)

// GetTodos returns all todos
func GetTodos(c *gin.Context) {
	var todos []models.Todo
	database.DB.Find(&todos)
	c.JSON(http.StatusOK, todos)
}

// CreateTodo creates a new todo
func CreateTodo(c *gin.Context) {
	var input models.Todo
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo := models.Todo{Title: input.Title, Completed: input.Completed}
	database.DB.Create(&todo)

	c.JSON(http.StatusCreated, todo)
}

// GetTodo returns a single todo by ID
func GetTodo(c *gin.Context) {
	var todo models.Todo
	if err := database.DB.Where("id = ?", c.Param("id")).First(&todo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	c.JSON(http.StatusOK, todo)
}

// UpdateTodo updates a todo
func UpdateTodo(c *gin.Context) {
	var todo models.Todo
	if err := database.DB.Where("id = ?", c.Param("id")).First(&todo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	var input models.Todo
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Model(&todo).Updates(input)
	c.JSON(http.StatusOK, todo)
}

// DeleteTodo deletes a todo
func DeleteTodo(c *gin.Context) {
	var todo models.Todo
	if err := database.DB.Where("id = ?", c.Param("id")).First(&todo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	database.DB.Delete(&todo)
	c.JSON(http.StatusOK, gin.H{"data": "Todo deleted"})
}
