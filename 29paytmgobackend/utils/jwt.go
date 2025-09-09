package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("sudhakar")

func GenerateJWT(userID int) (string, error) {
	claims := jwt.MapClaims{
		"userId": userID,                               //your custome data
		"exp":    time.Now().Add(time.Hour * 1).Unix(), //Expiration time (in seconds)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) // Create a new token with claims
	return token.SignedString(jwtSecret)                       // Sign it and get the final JWT string
}
