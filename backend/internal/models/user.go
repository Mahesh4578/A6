package models

import (
	"time"
)

type User struct {
	ID                   int        `json:"id" db:"id"`
	Email                string     `json:"email" db:"email"`
	Password             string     `json:"password,omitempty" db:"password"` // Omit from JSON responses
	FirstName            *string    `json:"first_name" db:"first_name"`
	LastName             *string    `json:"last_name" db:"last_name"`
	Phone                *string    `json:"phone" db:"phone"`
	Role                 string     `json:"role" db:"role"`
	EmailVerified        bool       `json:"email_verified" db:"email_verified"`
	VerificationToken    *string    `json:"-" db:"verification_token"` // Hidden from JSON
	ResetPasswordToken   *string    `json:"-" db:"reset_password_token"` // Hidden from JSON
	ResetPasswordExpires *time.Time `json:"-" db:"reset_password_expires"` // Hidden from JSON
	CreatedAt            time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at" db:"updated_at"`
}

// CreateUserRequest represents the request payload for user creation
type CreateUserRequest struct {
	Email     string  `json:"email" validate:"required,email"`
	Password  string  `json:"password" validate:"required,min=8"`
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Phone     *string `json:"phone"`
}

// LoginRequest represents the request payload for user login
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents the response for successful login
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// UpdateUserRequest represents the request payload for user updates
type UpdateUserRequest struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Phone     *string `json:"phone"`
}

// ChangePasswordRequest represents the request payload for password change
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
}

// ResetPasswordRequest represents the request payload for password reset
type ResetPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// ConfirmResetPasswordRequest represents the request payload for confirming password reset
type ConfirmResetPasswordRequest struct {
	Token    string `json:"token" validate:"required"`
	Password string `json:"password" validate:"required,min=8"`
}