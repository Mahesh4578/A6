package models

import (
	"time"
)

// Review represents a product review
type Review struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	ProductID int       `json:"product_id" db:"product_id"`
	Rating    int       `json:"rating" db:"rating"`
	Comment   *string   `json:"comment" db:"comment"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// ReviewWithUser represents a review with user information
type ReviewWithUser struct {
	Review
	User User `json:"user"`
}

// Notification represents a system notification
type Notification struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	Message   string    `json:"message" db:"message"`
	Read      bool      `json:"read" db:"read"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Coupon represents a discount coupon
type Coupon struct {
	ID                 int        `json:"id" db:"id"`
	Code               string     `json:"code" db:"code"`
	DiscountPercentage float64    `json:"discount_percentage" db:"discount_percentage"`
	ValidUntil         *time.Time `json:"valid_until" db:"valid_until"`
}

// CreateReviewRequest represents the request payload for review creation
type CreateReviewRequest struct {
	ProductID int     `json:"product_id" validate:"required"`
	Rating    int     `json:"rating" validate:"required,min=1,max=5"`
	Comment   *string `json:"comment"`
}

// UpdateReviewRequest represents the request payload for review updates
type UpdateReviewRequest struct {
	Rating  *int    `json:"rating" validate:"omitempty,min=1,max=5"`
	Comment *string `json:"comment"`
}

// CreateNotificationRequest represents the request payload for notification creation
type CreateNotificationRequest struct {
	UserID  int    `json:"user_id" validate:"required"`
	Message string `json:"message" validate:"required"`
}

// MarkNotificationReadRequest represents the request payload for marking notifications as read
type MarkNotificationReadRequest struct {
	NotificationIDs []int `json:"notification_ids" validate:"required"`
}

// CreateCouponRequest represents the request payload for coupon creation
type CreateCouponRequest struct {
	Code               string     `json:"code" validate:"required"`
	DiscountPercentage float64    `json:"discount_percentage" validate:"required,min=0,max=100"`
	ValidUntil         *time.Time `json:"valid_until"`
}

// UpdateCouponRequest represents the request payload for coupon updates
type UpdateCouponRequest struct {
	Code               *string    `json:"code"`
	DiscountPercentage *float64   `json:"discount_percentage" validate:"omitempty,min=0,max=100"`
	ValidUntil         *time.Time `json:"valid_until"`
}

// ApplyCouponRequest represents the request payload for applying a coupon
type ApplyCouponRequest struct {
	Code string `json:"code" validate:"required"`
}

// CouponValidationResponse represents the response for coupon validation
type CouponValidationResponse struct {
	Valid              bool    `json:"valid"`
	DiscountPercentage float64 `json:"discount_percentage"`
	DiscountAmount     float64 `json:"discount_amount"`
	Message            string  `json:"message"`
}

// ProductReviewSummary represents aggregate review data for a product
type ProductReviewSummary struct {
	ProductID    int     `json:"product_id"`
	AverageRating float64 `json:"average_rating"`
	TotalReviews int     `json:"total_reviews"`
	RatingCounts map[int]int `json:"rating_counts"` // Rating (1-5) -> Count
}

// NotificationStats represents notification statistics for a user
type NotificationStats struct {
	Total  int `json:"total"`
	Unread int `json:"unread"`
	Read   int `json:"read"`
}

// AdminDashboardStats represents statistics for admin dashboard
type AdminDashboardStats struct {
	TotalUsers         int     `json:"total_users"`
	TotalProducts      int     `json:"total_products"`
	TotalOrders        int     `json:"total_orders"`
	TotalRevenue       float64 `json:"total_revenue"`
	PendingOrders      int     `json:"pending_orders"`
	LowStockProducts   int     `json:"low_stock_products"`
	UnreadNotifications int    `json:"unread_notifications"`
}

// SalesReport represents sales data for reporting
type SalesReport struct {
	Date     time.Time `json:"date"`
	Orders   int       `json:"orders"`
	Revenue  float64   `json:"revenue"`
	Products int       `json:"products_sold"`
}

// TopSellingProduct represents a top-selling product
type TopSellingProduct struct {
	Product
	TotalSold int     `json:"total_sold"`
	Revenue   float64 `json:"revenue"`
}

// SearchResponse represents a generic search response
type SearchResponse struct {
	Query   string      `json:"query"`
	Results interface{} `json:"results"`
	Total   int         `json:"total"`
	Page    int         `json:"page"`
	Limit   int         `json:"limit"`
}

// APIResponse represents a generic API response
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

// PaginationMeta represents pagination metadata
type PaginationMeta struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

// EmailVerificationRequest represents email verification request
type EmailVerificationRequest struct {
	Token string `json:"token" validate:"required"`
}

// WebhookEvent represents a webhook event (for payment gateways, etc.)
type WebhookEvent struct {
	ID        int                    `json:"id" db:"id"`
	Source    string                 `json:"source" db:"source"` // razorpay, stripe, etc.
	EventType string                 `json:"event_type" db:"event_type"`
	Data      map[string]interface{} `json:"data" db:"data"`
	Processed bool                   `json:"processed" db:"processed"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
}