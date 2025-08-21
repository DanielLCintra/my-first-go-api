package main

import (
    "net/http"
    "my-first-go-api/internal/handlers"
    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default()

    r.GET("/", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"message": "Welcome to My First Go API!"})
    })

    r.GET("/get", handlers.HandleGet)
    r.POST("/post", handlers.HandlePost)

    r.Run(":8080")
}