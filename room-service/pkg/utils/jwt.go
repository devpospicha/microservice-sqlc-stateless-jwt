package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	ID          int         `json:"id"`
	Username    string      `json:"username"`
	RoleID      int         `json:"role_id"`
	AccessLevel int         `json:"access_level"`
	CompanyID   int         `json:"company_id"`
	Subject     interface{} `json:"sub"`
	jwt.MapClaims
}

func GenerateToken(userID int64, secret string, expiryHour int) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(time.Hour * time.Duration(expiryHour)).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateToken checks the string and returns the claims
func ValidateToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	// Check if token is valid and cast claims
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	// Corrected line here:
	return nil, errors.New("invalid token")
}
