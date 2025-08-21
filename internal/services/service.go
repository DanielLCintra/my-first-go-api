package services

import (
    "errors"
    "my-first-go-api/internal/models"
)

var users = []models.User{}

// GetUser retrieves a user by ID
func GetUser(id int) (*models.User, error) {
    for _, user := range users {
        if user.ID == id {
            return &user, nil
        }
    }
    return nil, errors.New("user not found")
}

// CreateProduct adds a new product to the list
func CreateProduct(product models.Product) {
    // Logic to create a product
}