package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/leelamahesh/A6/backend/internal/utils"
)

// ContextKey is a type for context keys
type ContextKey string

const (
	// UserContextKey is the key for user data in request context
	UserContextKey ContextKey = "user"
)

// AuthMiddleware validates JWT tokens and adds user info to request context
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondWithError(w, http.StatusUnauthorized, "Authorization header is required")
			return
		}

		// Extract token from header
		token, err := utils.ExtractTokenFromHeader(authHeader)
		if err != nil {
			respondWithError(w, http.StatusUnauthorized, "Invalid authorization header format")
			return
		}

		// Validate token
		claims, err := utils.ValidateJWT(token)
		if err != nil {
			respondWithError(w, http.StatusUnauthorized, "Invalid or expired token")
			return
		}

		// Add user info to request context
		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		r = r.WithContext(ctx)

		// Call next handler
		next.ServeHTTP(w, r)
	})
}

// RequireRole middleware ensures the user has the required role
func RequireRole(role string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get user from context
			user := GetUserFromContext(r.Context())
			if user == nil {
				respondWithError(w, http.StatusUnauthorized, "User not authenticated")
				return
			}

			// Check role
			if user.Role != role {
				respondWithError(w, http.StatusForbidden, "Insufficient permissions")
				return
			}

			// Call next handler
			next.ServeHTTP(w, r)
		})
	}
}

// OptionalAuth middleware that adds user info to context if token is present
// but doesn't require authentication
func OptionalAuth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			// Extract and validate token if present
			token, err := utils.ExtractTokenFromHeader(authHeader)
			if err == nil {
				claims, err := utils.ValidateJWT(token)
				if err == nil {
					// Add user info to request context
					ctx := context.WithValue(r.Context(), UserContextKey, claims)
					r = r.WithContext(ctx)
				}
			}
		}

		// Call next handler regardless of auth status
		next.ServeHTTP(w, r)
	})
}

// GetUserFromContext extracts user claims from request context
func GetUserFromContext(ctx context.Context) *utils.JWTClaims {
	user, ok := ctx.Value(UserContextKey).(*utils.JWTClaims)
	if !ok {
		return nil
	}
	return user
}

// RequireAdmin is a convenience function for admin-only endpoints
func RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return AuthMiddleware(RequireRole("admin")(next))
}

// RequireCustomer is a convenience function for customer endpoints
func RequireCustomer(next http.HandlerFunc) http.HandlerFunc {
	return AuthMiddleware(RequireRole("customer")(next))
}

// RequireAuth is a convenience function for any authenticated user
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return AuthMiddleware(next)
}

// respondWithError sends JSON error response
func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := map[string]string{
		"error": message,
	}
	
	json.NewEncoder(w).Encode(response)
}

// Chain combines multiple middlewares
func Chain(middlewares ...func(http.HandlerFunc) http.HandlerFunc) func(http.HandlerFunc) http.HandlerFunc {
	return func(final http.HandlerFunc) http.HandlerFunc {
		for i := len(middlewares) - 1; i >= 0; i-- {
			final = middlewares[i](final)
		}
		return final
	}
}