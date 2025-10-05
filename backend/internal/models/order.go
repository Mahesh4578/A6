package models

import (
	"time"
)

// Order represents an order in the e-commerce system
type Order struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	Status    string    `json:"status" db:"status"`
	Total     float64   `json:"total" db:"total"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// OrderItem represents an item within an order
type OrderItem struct {
	ID        int     `json:"id" db:"id"`
	OrderID   int     `json:"order_id" db:"order_id"`
	ProductID int     `json:"product_id" db:"product_id"`
	Quantity  int     `json:"quantity" db:"quantity"`
	Price     float64 `json:"price" db:"price"`
}

// OrderWithItems represents an order with its items
type OrderWithItems struct {
	Order
	Items []OrderItemWithProduct `json:"items"`
}

// OrderItemWithProduct represents an order item with product details
type OrderItemWithProduct struct {
	OrderItem
	Product Product `json:"product"`
}

// Cart represents a shopping cart
type Cart struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CartItem represents an item in a shopping cart
type CartItem struct {
	ID        int `json:"id" db:"id"`
	CartID    int `json:"cart_id" db:"cart_id"`
	ProductID int `json:"product_id" db:"product_id"`
	Quantity  int `json:"quantity" db:"quantity"`
}

// CartWithItems represents a cart with its items
type CartWithItems struct {
	Cart
	Items []CartItemWithProduct `json:"items"`
	Total float64               `json:"total"`
}

// CartItemWithProduct represents a cart item with product details
type CartItemWithProduct struct {
	CartItem
	Product   Product `json:"product"`
	Subtotal  float64 `json:"subtotal"`
}

// Payment represents a payment transaction
type Payment struct {
	ID                int       `json:"id" db:"id"`
	OrderID           int       `json:"order_id" db:"order_id"`
	RazorpayPaymentID *string   `json:"razorpay_payment_id" db:"razorpay_payment_id"`
	StripePaymentID   *string   `json:"stripe_payment_id" db:"stripe_payment_id"`
	Amount            float64   `json:"amount" db:"amount"`
	Status            string    `json:"status" db:"status"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// Address represents a user address
type Address struct {
	ID           int    `json:"id" db:"id"`
	UserID       int    `json:"user_id" db:"user_id"`
	AddressLine1 string `json:"address_line1" db:"address_line1"`
	AddressLine2 *string `json:"address_line2" db:"address_line2"`
	City         string `json:"city" db:"city"`
	State        string `json:"state" db:"state"`
	PostalCode   string `json:"postal_code" db:"postal_code"`
	Country      string `json:"country" db:"country"`
	IsDefault    bool   `json:"is_default" db:"is_default"`
}

// CreateOrderRequest represents the request payload for order creation
type CreateOrderRequest struct {
	Items []CreateOrderItemRequest `json:"items" validate:"required,min=1"`
}

// CreateOrderItemRequest represents an order item in the creation request
type CreateOrderItemRequest struct {
	ProductID int `json:"product_id" validate:"required"`
	Quantity  int `json:"quantity" validate:"required,min=1"`
}

// UpdateOrderStatusRequest represents the request payload for updating order status
type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=pending processing shipped delivered cancelled"`
}

// AddToCartRequest represents the request payload for adding items to cart
type AddToCartRequest struct {
	ProductID int `json:"product_id" validate:"required"`
	Quantity  int `json:"quantity" validate:"required,min=1"`
}

// UpdateCartItemRequest represents the request payload for updating cart items
type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" validate:"required,min=0"`
}

// CreatePaymentRequest represents the request payload for payment creation
type CreatePaymentRequest struct {
	OrderID           int     `json:"order_id" validate:"required"`
	PaymentMethod     string  `json:"payment_method" validate:"required,oneof=razorpay stripe"`
	RazorpayPaymentID *string `json:"razorpay_payment_id"`
	StripePaymentID   *string `json:"stripe_payment_id"`
}

// CreateAddressRequest represents the request payload for address creation
type CreateAddressRequest struct {
	AddressLine1 string  `json:"address_line1" validate:"required"`
	AddressLine2 *string `json:"address_line2"`
	City         string  `json:"city" validate:"required"`
	State        string  `json:"state" validate:"required"`
	PostalCode   string  `json:"postal_code" validate:"required"`
	Country      string  `json:"country" validate:"required"`
	IsDefault    bool    `json:"is_default"`
}

// UpdateAddressRequest represents the request payload for address updates
type UpdateAddressRequest struct {
	AddressLine1 *string `json:"address_line1"`
	AddressLine2 *string `json:"address_line2"`
	City         *string `json:"city"`
	State        *string `json:"state"`
	PostalCode   *string `json:"postal_code"`
	Country      *string `json:"country"`
	IsDefault    *bool   `json:"is_default"`
}

// OrderStatus constants
const (
	OrderStatusPending    = "pending"
	OrderStatusProcessing = "processing"
	OrderStatusShipped    = "shipped"
	OrderStatusDelivered  = "delivered"
	OrderStatusCancelled  = "cancelled"
)

// PaymentStatus constants
const (
	PaymentStatusPending   = "pending"
	PaymentStatusCompleted = "completed"
	PaymentStatusFailed    = "failed"
	PaymentStatusRefunded  = "refunded"
)

// CartSummary represents a summary of cart items for checkout
type CartSummary struct {
	TotalItems    int     `json:"total_items"`
	TotalQuantity int     `json:"total_quantity"`
	Subtotal      float64 `json:"subtotal"`
	Tax           float64 `json:"tax"`
	Shipping      float64 `json:"shipping"`
	Total         float64 `json:"total"`
}

// OrderSummary represents order statistics for dashboard
type OrderSummary struct {
	TotalOrders       int     `json:"total_orders"`
	TotalRevenue      float64 `json:"total_revenue"`
	AverageOrderValue float64 `json:"average_order_value"`
	PendingOrders     int     `json:"pending_orders"`
	ProcessingOrders  int     `json:"processing_orders"`
	ShippedOrders     int     `json:"shipped_orders"`
	DeliveredOrders   int     `json:"delivered_orders"`
	CancelledOrders   int     `json:"cancelled_orders"`
}