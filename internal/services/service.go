package services

import (
	"errors"
	"my-first-go-api/internal/models"
)

var users = []models.User{}

// ListUsers returns all users in memory
func ListUsers() []models.User {
	return users
}

// GetUser retrieves a user by ID
func GetUser(id string) (*models.User, error) {
	for i := range users {
		if users[i].ID == id {
			return &users[i], nil
		}
	}
	return nil, errors.New("user not found")
}

// CreateUser adds a new user to the list
func CreateUser(user models.User) {
	users = append(users, user)
}

// UpdateUser updates an existing user by ID
func UpdateUser(id string, updated models.User) error {
	for i := range users {
		if users[i].ID == id {
			users[i] = updated
			return nil
		}
	}
	return errors.New("user not found")
}

// DeleteUser removes a user by ID
func DeleteUser(id string) error {
	for i := range users {
		if users[i].ID == id {
			users = append(users[:i], users[i+1:]...)
			return nil
		}
	}
	return errors.New("user not found")
}
