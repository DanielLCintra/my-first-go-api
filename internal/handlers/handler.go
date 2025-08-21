package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "my-first-go-api/internal/models"
)

func HandleGet(c *gin.Context) {
    user := models.User{
        ID:    "1",
        Name:  "John Doe",
        Email: "john.doe@example.com",
    }
    c.JSON(http.StatusOK, user)
}

func HandlePost(c *gin.Context) {
    var user models.User
    if err := c.ShouldBindJSON(&user); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, user)
}