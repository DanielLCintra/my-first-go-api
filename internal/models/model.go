package models

// User representa um usuário da API
type User struct {
    ID    string `json:"id" example:"1"`
    Name  string `json:"name" example:"John Doe"`
    Email string `json:"email" example:"john.doe@example.com"`
}