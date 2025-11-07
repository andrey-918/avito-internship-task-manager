package main

import (
	"net/http"
	
	"github.com/gin-gonic/gin"
)

func main() {
	// Создаем роутер Gin
	router := gin.Default()
	
	// Простейший эндпоинт для проверки
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, World! Task Manager API is running!",
		})
	})
	
	// Запускаем сервер на порту 8080
	router.Run(":8080")
}