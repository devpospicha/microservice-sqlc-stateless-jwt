package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	return string(bytes), err
}

func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// EncryptPassword creates a hex-encoded HMAC-SHA256 hash of the password using a secret key.
func EncryptPassword(password string, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(password))
	return hex.EncodeToString(h.Sum(nil))
}

func EncryptPasswordAuth(password string, secret string) (string, error) {

	secretKey := []byte(secret)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password+string(secretKey)), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to generate hashed password: %v", err)
	}

	return string(hashedPassword), nil
}
func ComparePasswordss(hashedPassword, password string, secret string) error {
	secretKey := []byte(secret)

	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password+string(secretKey)))
}
