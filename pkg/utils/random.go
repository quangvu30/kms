package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
)

// GenerateRandomBytes generates cryptographically secure random bytes
func GenerateRandomBytes(length int) ([]byte, error) {
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return bytes, nil
}

// GenerateRandomString generates a random base64-encoded string
func GenerateRandomString(length int) (string, error) {
	bytes, err := GenerateRandomBytes(length)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes)[:length], nil
}

// GenerateRandomNumber generates a random number string of specified digits
func GenerateRandomNumber(digits int) (string, error) {
	if digits <= 0 {
		return "", fmt.Errorf("digits must be positive")
	}

	bytes, err := GenerateRandomBytes(digits)
	if err != nil {
		return "", err
	}

	result := ""
	for _, b := range bytes {
		result += fmt.Sprintf("%d", b%10)
	}

	return result[:digits], nil
}

// GenerateRandomOTP generates a random numeric OTP of specified length
func GenerateRandomOTP(length int) string {
	if length <= 0 {
		length = 6
	}

	// Generate random bytes
	max := int64(1)
	for i := 0; i < length; i++ {
		max *= 10
	}

	// Generate random number
	n, err := rand.Int(rand.Reader, big.NewInt(max))
	if err != nil {
		// Fallback to timestamp-based OTP if random fails
		return fmt.Sprintf("%0*d", length, time.Now().UnixNano()%max)
	}

	// Format with leading zeros
	return fmt.Sprintf("%0*d", length, n.Int64())
}

// GenerateID generates a random alphanumeric ID of specified length
func GenerateID(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)

	for i := 0; i < length; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return uuid.New().String()[:length] // Fallback to UUID if random fails
		}
		result[i] = charset[idx.Int64()]
	}

	return string(result)
}
