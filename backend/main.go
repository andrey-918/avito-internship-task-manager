package main

import (
	"log"
	"net/http"
	
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	
	// Группируем API routes
	api := router.Group("/api/v1")
	{
		api.GET("/health", healthCheck)
		api.GET("/tasks", getTasks)
		api.POST("/tasks", createTask)
		api.GET("/tasks/:id", getTaskByID)
		api.PUT("/tasks/:id", updateTask)
		api.DELETE("/tasks/:id", deleteTask)
	}
	
	log.Println("Server starting on :8080")
	router.Run(":8080")
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"service":   "Task Manager API",
		"version":   "1.0",
	})
}

// Заглушки для обработчиков
func getTasks(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get all tasks - TODO"})
}

func createTask(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Create task - TODO"})
}

func getTaskByID(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"message": "Get task " + id + " - TODO"})
}

func updateTask(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"message": "Update task " + id + " - TODO"})
}

func deleteTask(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"message": "Delete task " + id + " - TODO"})
}