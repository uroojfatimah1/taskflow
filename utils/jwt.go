package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type SignedDetails struct {
	UserID   string `json:"user_id"`
	UserType string `json:"user_type"`
	UserName string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

var secretKey = []byte(os.Getenv("SECRET_KEY"))

func GenerateAllTokens(email, userName, userType, userID string) (string, string, error) {

	// Access Token (15 mins)
	claims := SignedDetails{
		Email:    email,
		UserName: userName,
		UserType: userType,
		UserID:   userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			Issuer:    "task-management",
		},
	}

	// Refresh Token (7 days)
	refreshClaims := SignedDetails{
		Email:    email,
		UserName: userName,
		UserType: userType,
		UserID:   userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			Issuer:    "task-management",
		},
	}

	// Generate tokens
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secretKey)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(secretKey)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}
