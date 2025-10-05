package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

const (
	// SaltLength is the length of salt in bytes
	SaltLength = 16
	// HashIterations is the number of iterations for PBKDF2
	HashIterations = 10000
)

// HashPassword creates a hash of the password using SHA256 with salt
// This is a simplified implementation - for production, consider using PBKDF2 or Argon2
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	
	// Generate random salt
	salt := make([]byte, SaltLength)
	_, err := rand.Read(salt)
	if err != nil {
		return "", fmt.Errorf("failed to generate salt: %v", err)
	}
	
	// Create hash with salt
	hash := hashWithSalt(password, salt)
	
	// Combine salt and hash
	saltHex := hex.EncodeToString(salt)
	hashHex := hex.EncodeToString(hash)
	
	return saltHex + ":" + hashHex, nil
}

// VerifyPassword verifies if the provided password matches the stored hash
func VerifyPassword(password, storedHash string) bool {
	if password == "" || storedHash == "" {
		return false
	}
	
	// Split stored hash into salt and hash
	parts := strings.Split(storedHash, ":")
	if len(parts) != 2 {
		return false
	}
	
	saltHex := parts[0]
	expectedHashHex := parts[1]
	
	// Decode salt from hex
	salt, err := hex.DecodeString(saltHex)
	if err != nil {
		return false
	}
	
	// Decode expected hash from hex
	expectedHash, err := hex.DecodeString(expectedHashHex)
	if err != nil {
		return false
	}
	
	// Hash the provided password with the same salt
	actualHash := hashWithSalt(password, salt)
	
	// Compare hashes using constant-time comparison
	return constantTimeCompare(actualHash, expectedHash)
}

// hashWithSalt creates a hash using SHA256 with the provided salt
// This implements a simplified PBKDF2-like approach
func hashWithSalt(password string, salt []byte) []byte {
	// Convert password to bytes
	passwordBytes := []byte(password)
	
	// Initial hash with salt
	hasher := sha256.New()
	hasher.Write(passwordBytes)
	hasher.Write(salt)
	result := hasher.Sum(nil)
	
	// Apply multiple iterations to strengthen the hash
	for i := 1; i < HashIterations; i++ {
		hasher.Reset()
		hasher.Write(result)
		hasher.Write(salt)
		result = hasher.Sum(nil)
	}
	
	return result
}

// constantTimeCompare performs constant-time comparison of two byte slices
// This prevents timing attacks
func constantTimeCompare(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	
	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}
	
	return result == 0
}

// GenerateRandomToken generates a random token for password reset, email verification, etc.
func GenerateRandomToken(length int) (string, error) {
	if length <= 0 {
		return "", errors.New("token length must be positive")
	}
	
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", fmt.Errorf("failed to generate random token: %v", err)
	}
	
	return hex.EncodeToString(bytes), nil
}

// ValidatePasswordStrength validates password strength
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	
	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false
	
	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= '0' && char <= '9':
			hasDigit = true
		case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:,.<>?", char):
			hasSpecial = true
		}
	}
	
	if !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return errors.New("password must contain at least one lowercase letter")
	}
	if !hasDigit {
		return errors.New("password must contain at least one digit")
	}
	if !hasSpecial {
		return errors.New("password must contain at least one special character")
	}
	
	return nil
}