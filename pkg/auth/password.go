package auth

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const defaultBcryptCost = bcrypt.DefaultCost

// HashPassword generates a bcrypt hash of the plaintext password.
func HashPassword(plaintext string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), defaultBcryptCost)
	if err != nil {
		return "", fmt.Errorf("auth - HashPassword: %w", err)
	}

	return string(hash), nil
}

// CheckPasswordHash compares a plaintext password against a bcrypt hash.
// Returns nil if they match, or an error if they don't.
func CheckPasswordHash(plaintext, hash string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plaintext))
	if err != nil {
		return fmt.Errorf("auth - CheckPasswordHash: %w", err)
	}

	return nil
}
