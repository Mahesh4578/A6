package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/repository"
)

type PaymentService interface {
	CreatePayment(paymentReq *models.CreatePaymentRequest, userID int) (*models.Payment, error)
	GetPayment(paymentID int, userID int) (*models.Payment, error)
	GetPaymentsByUser(userID int, page, limit int) ([]models.Payment, error)
	GetPaymentsByOrder(orderID int, userID int) ([]models.Payment, error)
	UpdatePaymentStatus(paymentID int, status string) error
	GetPaymentStats(userID *int) (map[string]interface{}, error)
	
	// Razorpay specific methods
	CreateRazorpayOrder(orderID int, userID int) (*RazorpayOrderResponse, error)
	VerifyRazorpayPayment(razorpayOrderID, razorpayPaymentID, razorpaySignature string) error
	HandleRazorpayWebhook(payload []byte, signature string) error
	
	// Payment validation
	ValidatePaymentStatus(status string) error
	GetPaymentByRazorpayID(razorpayPaymentID string) (*models.Payment, error)
	GetPaymentByStripeID(stripePaymentID string) (*models.Payment, error)
}

type paymentService struct {
	paymentRepo repository.PaymentRepository
	orderRepo   repository.OrderRepository
	razorpayKey string
	razorpaySecret string
}

// RazorpayOrderResponse represents the response from Razorpay order creation
type RazorpayOrderResponse struct {
	ID     string  `json:"id"`
	Entity string  `json:"entity"`
	Amount int     `json:"amount"`
	Currency string `json:"currency"`
	Status string  `json:"status"`
}

func NewPaymentService(paymentRepo repository.PaymentRepository, orderRepo repository.OrderRepository, razorpayKey, razorpaySecret string) PaymentService {
	return &paymentService{
		paymentRepo:    paymentRepo,
		orderRepo:      orderRepo,
		razorpayKey:    razorpayKey,
		razorpaySecret: razorpaySecret,
	}
}

func (s *paymentService) CreatePayment(paymentReq *models.CreatePaymentRequest, userID int) (*models.Payment, error) {
	// Validate input
	if paymentReq.OrderID <= 0 {
		return nil, fmt.Errorf("invalid order ID: %d", paymentReq.OrderID)
	}

	// Verify that the order belongs to the user
	order, err := s.orderRepo.GetOrderByID(paymentReq.OrderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %v", err)
	}

	if order.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	// Check if order is in a valid state for payment
	if order.Status != models.OrderStatusPending {
		return nil, fmt.Errorf("order is not in a valid state for payment (current status: %s)", order.Status)
	}

	// Validate payment method
	if paymentReq.PaymentMethod != "razorpay" && paymentReq.PaymentMethod != "stripe" {
		return nil, fmt.Errorf("invalid payment method: %s", paymentReq.PaymentMethod)
	}

	// Check if payment method specific ID is provided
	if paymentReq.PaymentMethod == "razorpay" && (paymentReq.RazorpayPaymentID == nil || *paymentReq.RazorpayPaymentID == "") {
		return nil, fmt.Errorf("razorpay payment ID is required for razorpay payments")
	}

	if paymentReq.PaymentMethod == "stripe" && (paymentReq.StripePaymentID == nil || *paymentReq.StripePaymentID == "") {
		return nil, fmt.Errorf("stripe payment ID is required for stripe payments")
	}

	// Create the payment
	return s.paymentRepo.CreatePayment(paymentReq)
}

func (s *paymentService) GetPayment(paymentID int, userID int) (*models.Payment, error) {
	if paymentID <= 0 {
		return nil, fmt.Errorf("invalid payment ID: %d", paymentID)
	}

	// Get the payment
	payment, err := s.paymentRepo.GetPaymentByID(paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %v", err)
	}

	// Verify that the payment's order belongs to the user
	order, err := s.orderRepo.GetOrderByID(payment.OrderID)
	if err != nil {
		return nil, fmt.Errorf("associated order not found: %v", err)
	}

	if order.UserID != userID {
		return nil, fmt.Errorf("payment not found")
	}

	return payment, nil
}

func (s *paymentService) GetPaymentsByUser(userID int, page, limit int) ([]models.Payment, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}

	// Set default pagination values
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	return s.paymentRepo.GetPaymentsByUserID(userID, page, limit)
}

func (s *paymentService) GetPaymentsByOrder(orderID int, userID int) ([]models.Payment, error) {
	if orderID <= 0 {
		return nil, fmt.Errorf("invalid order ID: %d", orderID)
	}

	// Verify that the order belongs to the user
	order, err := s.orderRepo.GetOrderByID(orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %v", err)
	}

	if order.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	return s.paymentRepo.GetPaymentsByOrderID(orderID)
}

func (s *paymentService) UpdatePaymentStatus(paymentID int, status string) error {
	if paymentID <= 0 {
		return fmt.Errorf("invalid payment ID: %d", paymentID)
	}

	// Validate status
	if err := s.ValidatePaymentStatus(status); err != nil {
		return err
	}

	return s.paymentRepo.UpdatePaymentStatus(paymentID, status)
}

func (s *paymentService) GetPaymentStats(userID *int) (map[string]interface{}, error) {
	return s.paymentRepo.GetPaymentStats(userID)
}

// Razorpay specific methods

func (s *paymentService) CreateRazorpayOrder(orderID int, userID int) (*RazorpayOrderResponse, error) {
	// Get the order details
	order, err := s.orderRepo.GetOrderByID(orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %v", err)
	}

	// Verify ownership
	if order.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	// Check if order is in valid state
	if order.Status != models.OrderStatusPending {
		return nil, fmt.Errorf("order is not in a valid state for payment")
	}

	// Convert amount to paisa (Razorpay expects amount in smallest currency unit)
	amountInPaisa := int(order.Total * 100)

	// In a real implementation, you would make an API call to Razorpay here
	// For now, we'll simulate the response
	razorpayOrder := &RazorpayOrderResponse{
		ID:       fmt.Sprintf("order_%d_%d", orderID, userID),
		Entity:   "order",
		Amount:   amountInPaisa,
		Currency: "INR",
		Status:   "created",
	}

	return razorpayOrder, nil
}

func (s *paymentService) VerifyRazorpayPayment(razorpayOrderID, razorpayPaymentID, razorpaySignature string) error {
	// Create the signature verification string
	signaturePayload := razorpayOrderID + "|" + razorpayPaymentID

	// Create HMAC hash
	h := hmac.New(sha256.New, []byte(s.razorpaySecret))
	h.Write([]byte(signaturePayload))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	// Compare signatures
	if !hmac.Equal([]byte(razorpaySignature), []byte(expectedSignature)) {
		return fmt.Errorf("invalid razorpay signature")
	}

	// Update payment status to completed
	updates := map[string]interface{}{
		"status": models.PaymentStatusCompleted,
	}
	err := s.paymentRepo.UpdatePaymentByRazorpayID(razorpayPaymentID, updates)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %v", err)
	}

	// Get the payment to update associated order
	payment, err := s.paymentRepo.GetPaymentByRazorpayID(razorpayPaymentID)
	if err != nil {
		return fmt.Errorf("failed to get payment details: %v", err)
	}

	// Update order status to processing
	err = s.orderRepo.UpdateOrderStatus(payment.OrderID, models.OrderStatusProcessing)
	if err != nil {
		// Log error but don't fail the payment verification
		// The payment is successful, order status update is secondary
	}

	return nil
}

func (s *paymentService) HandleRazorpayWebhook(payload []byte, signature string) error {
	// Verify webhook signature
	expectedSignature := s.generateWebhookSignature(payload)
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return fmt.Errorf("invalid webhook signature")
	}

	// In a real implementation, you would parse the webhook payload
	// and handle different event types (payment.captured, payment.failed, etc.)
	
	// For now, we'll implement a basic structure
	// webhookData := make(map[string]interface{})
	// err := json.Unmarshal(payload, &webhookData)
	// if err != nil {
	//     return fmt.Errorf("failed to parse webhook payload: %v", err)
	// }

	// Handle webhook events based on event type
	// eventType := webhookData["event"].(string)
	// switch eventType {
	// case "payment.captured":
	//     // Handle successful payment
	// case "payment.failed":
	//     // Handle failed payment
	// default:
	//     // Unknown event type
	// }

	return nil
}

func (s *paymentService) ValidatePaymentStatus(status string) error {
	validStatuses := []string{
		models.PaymentStatusPending,
		models.PaymentStatusCompleted,
		models.PaymentStatusFailed,
		models.PaymentStatusRefunded,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return nil
		}
	}

	return fmt.Errorf("invalid payment status: %s", status)
}

func (s *paymentService) GetPaymentByRazorpayID(razorpayPaymentID string) (*models.Payment, error) {
	if razorpayPaymentID == "" {
		return nil, fmt.Errorf("razorpay payment ID cannot be empty")
	}

	return s.paymentRepo.GetPaymentByRazorpayID(razorpayPaymentID)
}

func (s *paymentService) GetPaymentByStripeID(stripePaymentID string) (*models.Payment, error) {
	if stripePaymentID == "" {
		return nil, fmt.Errorf("stripe payment ID cannot be empty")
	}

	return s.paymentRepo.GetPaymentByStripeID(stripePaymentID)
}

// Utility methods

func (s *paymentService) generateWebhookSignature(payload []byte) string {
	h := hmac.New(sha256.New, []byte(s.razorpaySecret))
	h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}

// ProcessRefund processes a payment refund
func (s *paymentService) ProcessRefund(paymentID int, amount *float64) error {
	// Get payment details
	payment, err := s.paymentRepo.GetPaymentByID(paymentID)
	if err != nil {
		return fmt.Errorf("payment not found: %v", err)
	}

	// Check if payment can be refunded
	if payment.Status != models.PaymentStatusCompleted {
		return fmt.Errorf("only completed payments can be refunded")
	}

	// Validate refund amount
	refundAmount := payment.Amount
	if amount != nil {
		if *amount <= 0 || *amount > payment.Amount {
			return fmt.Errorf("invalid refund amount")
		}
		refundAmount = *amount
	}

	// In a real implementation, you would call the payment gateway's refund API here
	// For Razorpay: POST /v1/payments/{payment_id}/refund with amount: refundAmount
	// For Stripe: POST /v1/refunds with amount: refundAmount
	_ = refundAmount // Used in actual payment gateway API call

	// Update payment status
	status := models.PaymentStatusRefunded
	if amount != nil && *amount < payment.Amount {
		// Partial refund - you might want to track this differently
		status = models.PaymentStatusRefunded
	}

	err = s.paymentRepo.UpdatePaymentStatus(paymentID, status)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %v", err)
	}

	// Update associated order status if fully refunded
	if amount == nil || *amount == payment.Amount {
		err = s.orderRepo.UpdateOrderStatus(payment.OrderID, models.OrderStatusCancelled)
		if err != nil {
			// Log error but don't fail the refund process
		}
	}

	return nil
}

// GetPaymentMethods returns available payment methods
func (s *paymentService) GetPaymentMethods() []map[string]interface{} {
	methods := []map[string]interface{}{
		{
			"id":          "razorpay",
			"name":        "Razorpay",
			"description": "Pay with UPI, Cards, Net Banking, Wallets",
			"enabled":     s.razorpayKey != "",
			"types":       []string{"upi", "card", "netbanking", "wallet"},
		},
	}

	// Add Stripe if configured
	// if s.stripeKey != "" {
	//     methods = append(methods, map[string]interface{}{
	//         "id":          "stripe",
	//         "name":        "Stripe",
	//         "description": "International payment processing",
	//         "enabled":     true,
	//         "types":       []string{"card"},
	//     })
	// }

	return methods
}

// ValidatePaymentAmount validates payment amount against order total
func (s *paymentService) ValidatePaymentAmount(orderID int, amount float64) error {
	order, err := s.orderRepo.GetOrderByID(orderID)
	if err != nil {
		return fmt.Errorf("order not found: %v", err)
	}

	if amount != order.Total {
		return fmt.Errorf("payment amount (%.2f) does not match order total (%.2f)", amount, order.Total)
	}

	return nil
}

// GetPaymentSummary returns payment summary for dashboard
func (s *paymentService) GetPaymentSummary(userID *int) (*PaymentSummary, error) {
	stats, err := s.GetPaymentStats(userID)
	if err != nil {
		return nil, err
	}

	summary := &PaymentSummary{
		TotalPayments: stats["total_payments"].(int),
		TotalAmount:   stats["total_amount"].(float64),
	}

	// Parse payments by status
	if paymentsByStatus, ok := stats["payments_by_status"].(map[string]map[string]interface{}); ok {
		if pending, exists := paymentsByStatus[models.PaymentStatusPending]; exists {
			summary.PendingPayments = pending["count"].(int)
			summary.PendingAmount = pending["amount"].(float64)
		}
		if completed, exists := paymentsByStatus[models.PaymentStatusCompleted]; exists {
			summary.CompletedPayments = completed["count"].(int)
			summary.CompletedAmount = completed["amount"].(float64)
		}
		if failed, exists := paymentsByStatus[models.PaymentStatusFailed]; exists {
			summary.FailedPayments = failed["count"].(int)
		}
		if refunded, exists := paymentsByStatus[models.PaymentStatusRefunded]; exists {
			summary.RefundedPayments = refunded["count"].(int)
			summary.RefundedAmount = refunded["amount"].(float64)
		}
	}

	return summary, nil
}

// PaymentSummary represents payment statistics summary
type PaymentSummary struct {
	TotalPayments     int     `json:"total_payments"`
	TotalAmount       float64 `json:"total_amount"`
	PendingPayments   int     `json:"pending_payments"`
	PendingAmount     float64 `json:"pending_amount"`
	CompletedPayments int     `json:"completed_payments"`
	CompletedAmount   float64 `json:"completed_amount"`
	FailedPayments    int     `json:"failed_payments"`
	RefundedPayments  int     `json:"refunded_payments"`
	RefundedAmount    float64 `json:"refunded_amount"`
}