package entity

import "time"

// User represents the core user domain model.
type User struct {
	ID           int64     `json:"id"`
	FullName     string    `json:"full_name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// RegisterInput contains validated input for creating a new user.
type RegisterInput struct {
	FullName string
	Email    string
	Password string
}

// LoginInput contains validated input for user login.
type LoginInput struct {
	Email    string
	Password string
}
