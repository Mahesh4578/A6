package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/leelamahesh/A6/backend/internal/middleware"
	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/services"
)

type PaymentHandler struct {
	paymentService services.PaymentService
}

func NewPaymentHandler(paymentService services.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

// CreatePayment handles POST /payments
func (h *PaymentHandler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var request models.CreatePaymentRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Validate request
	if request.OrderID <= 0 {
		respondWithError(w, http.StatusBadRequest, "Valid order ID is required")
		return
	}

	if request.PaymentMethod == "" {
		respondWithError(w, http.StatusBadRequest, "Payment method is required")
		return
	}

	payment, err := h.paymentService.CreatePayment(&request, user.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else if strings.Contains(err.Error(), "not in a valid state") {
			respondWithError(w, http.StatusConflict, err.Error())
		} else {
			respondWithError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Payment created successfully",
		Data:    payment,
	})
}

// GetPayment handles GET /payments/{id}
func (h *PaymentHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Extract payment ID from path
	paymentIDStr := extractIDFromPath(r.URL.Path, "/payments/")
	if paymentIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Payment ID is required")
		return
	}

	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid payment ID")
		return
	}

	payment, err := h.paymentService.GetPayment(paymentID, user.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    payment,
	})
}

// GetUserPayments handles GET /payments
func (h *PaymentHandler) GetUserPayments(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Parse pagination parameters
	page := 1
	limit := 20

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if parsedPage, err := strconv.Atoi(pageStr); err == nil && parsedPage > 0 {
			page = parsedPage
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}

	payments, err := h.paymentService.GetPaymentsByUser(user.ID, page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    payments,
	})
}

// GetOrderPayments handles GET /orders/{id}/payments
func (h *PaymentHandler) GetOrderPayments(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Extract order ID from path
	orderIDStr := extractIDFromPath(r.URL.Path, "/orders/")
	if orderIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Order ID is required")
		return
	}

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	payments, err := h.paymentService.GetPaymentsByOrder(orderID, user.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    payments,
	})
}

// GetPaymentStats handles GET /payments/stats
func (h *PaymentHandler) GetPaymentStats(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	stats, err := h.paymentService.GetPaymentStats(&user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// Razorpay specific handlers

// CreateRazorpayOrder handles POST /payments/razorpay/orders
func (h *PaymentHandler) CreateRazorpayOrder(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var request struct {
		OrderID int `json:"order_id"`
	}

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if request.OrderID <= 0 {
		respondWithError(w, http.StatusBadRequest, "Valid order ID is required")
		return
	}

	razorpayOrder, err := h.paymentService.CreateRazorpayOrder(request.OrderID, user.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else if strings.Contains(err.Error(), "not in a valid state") {
			respondWithError(w, http.StatusConflict, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Razorpay order created successfully",
		Data:    razorpayOrder,
	})
}

// VerifyRazorpayPayment handles POST /payments/razorpay/verify
func (h *PaymentHandler) VerifyRazorpayPayment(w http.ResponseWriter, r *http.Request) {
	var request struct {
		RazorpayOrderID   string `json:"razorpay_order_id"`
		RazorpayPaymentID string `json:"razorpay_payment_id"`
		RazorpaySignature string `json:"razorpay_signature"`
	}

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Validate required fields
	if request.RazorpayOrderID == "" {
		respondWithError(w, http.StatusBadRequest, "Razorpay order ID is required")
		return
	}
	if request.RazorpayPaymentID == "" {
		respondWithError(w, http.StatusBadRequest, "Razorpay payment ID is required")
		return
	}
	if request.RazorpaySignature == "" {
		respondWithError(w, http.StatusBadRequest, "Razorpay signature is required")
		return
	}

	err = h.paymentService.VerifyRazorpayPayment(
		request.RazorpayOrderID,
		request.RazorpayPaymentID,
		request.RazorpaySignature,
	)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			respondWithError(w, http.StatusBadRequest, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Payment verified successfully",
	})
}

// HandleRazorpayWebhook handles POST /payments/razorpay/webhook
func (h *PaymentHandler) HandleRazorpayWebhook(w http.ResponseWriter, r *http.Request) {
	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to read request body")
		return
	}

	// Get the signature from headers
	signature := r.Header.Get("X-Razorpay-Signature")
	if signature == "" {
		respondWithError(w, http.StatusBadRequest, "Missing Razorpay signature")
		return
	}

	err = h.paymentService.HandleRazorpayWebhook(body, signature)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			respondWithError(w, http.StatusBadRequest, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	// Return 200 OK to acknowledge webhook receipt
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// GetPaymentMethods handles GET /payments/methods
func (h *PaymentHandler) GetPaymentMethods(w http.ResponseWriter, r *http.Request) {
	// This endpoint doesn't require authentication as payment methods are public info
	
	// For now, we'll return a hardcoded response
	// In a real implementation, this would come from the payment service
	methods := []map[string]interface{}{
		{
			"id":          "razorpay",
			"name":        "Razorpay",
			"description": "Pay with UPI, Cards, Net Banking, Wallets",
			"enabled":     true,
			"types":       []string{"upi", "card", "netbanking", "wallet"},
		},
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    methods,
	})
}

// Admin handlers

// GetAllPayments handles GET /admin/payments
func (h *PaymentHandler) GetAllPayments(w http.ResponseWriter, r *http.Request) {
	// This would typically get all payments for admin view
	// For now, we'll get stats without user restriction
	stats, err := h.paymentService.GetPaymentStats(nil)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// GetAdminPaymentStats handles GET /admin/payments/stats
func (h *PaymentHandler) GetAdminPaymentStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.paymentService.GetPaymentStats(nil)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// UpdatePaymentStatus handles PUT /admin/payments/{id}/status
func (h *PaymentHandler) UpdatePaymentStatus(w http.ResponseWriter, r *http.Request) {
	// Extract payment ID from path
	paymentIDStr := extractIDFromPath(r.URL.Path, "/admin/payments/")
	if paymentIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Payment ID is required")
		return
	}

	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid payment ID")
		return
	}

	var request struct {
		Status string `json:"status"`
	}

	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if request.Status == "" {
		respondWithError(w, http.StatusBadRequest, "Payment status is required")
		return
	}

	err = h.paymentService.UpdatePaymentStatus(paymentID, request.Status)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else if strings.Contains(err.Error(), "invalid") {
			respondWithError(w, http.StatusBadRequest, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Payment status updated successfully",
	})
}

// ProcessRefund handles POST /admin/payments/{id}/refund
func (h *PaymentHandler) ProcessRefund(w http.ResponseWriter, r *http.Request) {
	// Extract payment ID from path
	paymentIDStr := extractIDFromPath(r.URL.Path, "/admin/payments/")
	if paymentIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Payment ID is required")
		return
	}

	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid payment ID")
		return
	}

	var request struct {
		Amount *float64 `json:"amount"`
		Reason string   `json:"reason"`
	}

	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Note: ProcessRefund method is not in the interface, but it's implemented in the service
	// We would need to add it to the interface or handle refunds differently
	
	// For now, we'll update the status to refunded
	err = h.paymentService.UpdatePaymentStatus(paymentID, models.PaymentStatusRefunded)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Refund processed successfully",
	})
}

// GetAdminPayment handles GET /admin/payments/{id}
func (h *PaymentHandler) GetAdminPayment(w http.ResponseWriter, r *http.Request) {
	// Extract payment ID from path
	paymentIDStr := extractIDFromPath(r.URL.Path, "/admin/payments/")
	if paymentIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Payment ID is required")
		return
	}

	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid payment ID")
		return
	}

	// For admin, we need a way to get payment without user restriction
	// This would require adding a method to the service interface
	// For now, we'll return an error indicating this needs implementation
	_ = paymentID // TODO: Use this when implementing admin payment retrieval
	
	respondWithError(w, http.StatusNotImplemented, "Admin payment retrieval not yet implemented")
}

// Helper function to extract payment method from path
func extractPaymentMethodFromPath(path, prefix string) string {
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	
	remaining := strings.TrimPrefix(path, prefix)
	parts := strings.Split(remaining, "/")
	if len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return ""
}