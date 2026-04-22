// Package auth provides shared authentication utilities for all microservices.
// It uses github.com/golang-jwt/jwt/v4 for token signing and validation,
// with safe claim parsing that never panics on malformed tokens.
package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// TokenClaims holds the standard JWT claims used across all services.
type TokenClaims struct {
	jwt.RegisteredClaims
	UserID int64  `json:"user_id"`
	Role   string `json:"role,omitempty"`
}

// TokenPair contains an access token and a refresh token with their expiry times.
type TokenPair struct {
	AccessToken           string    `json:"access_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshToken          string    `json:"refresh_token"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
}

// GenerateTokenPair creates a new access/refresh token pair for the given user.
// Access tokens are short-lived (accessTTL), refresh tokens are long-lived (refreshTTL).
func GenerateTokenPair(secretKey string, userID int64, role string, accessTTL, refreshTTL time.Duration) (*TokenPair, error) {
	now := time.Now()

	accessExpiresAt := now.Add(accessTTL)
	accessToken, err := signToken(secretKey, userID, role, now, accessExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("auth - GenerateTokenPair - signToken(access): %w", err)
	}

	refreshExpiresAt := now.Add(refreshTTL)
	refreshToken, err := signToken(secretKey, userID, role, now, refreshExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("auth - GenerateTokenPair - signToken(refresh): %w", err)
	}

	return &TokenPair{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshExpiresAt,
	}, nil
}

// ParseAndValidateToken parses a JWT string, validates its signature and expiry,
// and returns the claims. Returns an error if the token is invalid, expired, or
// has unexpected claims. This function never panics on malformed input.
func ParseAndValidateToken(secretKey string, tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secretKey), nil
	})
	if err != nil {
		return nil, fmt.Errorf("auth - ParseAndValidateToken - jwt.Parse: %w", err)
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("auth - ParseAndValidateToken: invalid token claims")
	}

	if claims.UserID <= 0 {
		return nil, fmt.Errorf("auth - ParseAndValidateToken: missing or invalid user_id in claims")
	}

	return claims, nil
}

func signToken(secretKey string, userID int64, role string, issuedAt, expiresAt time.Time) (string, error) {
	claims := TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
		UserID: userID,
		Role:   role,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", fmt.Errorf("signToken: %w", err)
	}

	return signed, nil
}
