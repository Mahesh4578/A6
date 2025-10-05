package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// JWTClaims represents the JWT claims
type JWTClaims struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role,omitempty"`
	Exp   int64  `json:"exp"`
	Iat   int64  `json:"iat"`
}

// JWTHeader represents the JWT header
type JWTHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

var jwtSecret = []byte("your_secret_key_here_change_in_production")

// SetJWTSecret sets the JWT secret key
func SetJWTSecret(secret []byte) {
	jwtSecret = secret
}

// GenerateJWT creates a new JWT token using standard library
func GenerateJWT(userID int, email, role string) (string, error) {
	// Create header
	header := JWTHeader{
		Alg: "HS256",
		Typ: "JWT",
	}
	
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	
	// Create claims
	now := time.Now().Unix()
	claims := JWTClaims{
		ID:    userID,
		Email: email,
		Role:  role,
		Exp:   now + 3600*24, // 24 hours
		Iat:   now,
	}
	
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	
	// Base64 encode header and claims
	headerEncoded := base64.RawURLEncoding.EncodeToString(headerJSON)
	claimsEncoded := base64.RawURLEncoding.EncodeToString(claimsJSON)
	
	// Create signature
	message := headerEncoded + "." + claimsEncoded
	signature := createSignature(message, jwtSecret)
	
	// Combine all parts
	token := message + "." + signature
	
	return token, nil
}

// ValidateJWT validates and parses a JWT token using standard library
func ValidateJWT(tokenString string) (*JWTClaims, error) {
	// Split token into parts
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token format")
	}
	
	headerEncoded := parts[0]
	claimsEncoded := parts[1]
	signatureEncoded := parts[2]
	
	// Verify signature
	message := headerEncoded + "." + claimsEncoded
	expectedSignature := createSignature(message, jwtSecret)
	
	if !hmac.Equal([]byte(signatureEncoded), []byte(expectedSignature)) {
		return nil, errors.New("invalid token signature")
	}
	
	// Decode claims
	claimsJSON, err := base64.RawURLEncoding.DecodeString(claimsEncoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode claims: %v", err)
	}
	
	var claims JWTClaims
	err = json.Unmarshal(claimsJSON, &claims)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal claims: %v", err)
	}
	
	// Check expiration
	if time.Now().Unix() > claims.Exp {
		return nil, errors.New("token has expired")
	}
	
	return &claims, nil
}

// createSignature creates HMAC-SHA256 signature
func createSignature(message string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(message))
	signature := h.Sum(nil)
	return base64.RawURLEncoding.EncodeToString(signature)
}

// ExtractTokenFromHeader extracts JWT token from Authorization header
func ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("authorization header is missing")
	}
	
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", errors.New("invalid authorization header format")
	}
	
	return parts[1], nil
}