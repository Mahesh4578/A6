package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/leelamahesh/A6/backend/internal/middleware"
	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/services"
)

type OrderHandler struct {
	orderService services.OrderService
}

func NewOrderHandler(orderService services.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// CreateOrder handles POST /orders
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var request models.CreateOrderRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Validate request
	if len(request.Items) == 0 {
		respondWithError(w, http.StatusBadRequest, "Order must contain at least one item")
		return
	}

	for _, item := range request.Items {
		if item.ProductID <= 0 {
			respondWithError(w, http.StatusBadRequest, "Invalid product ID")
			return
		}
		if item.Quantity <= 0 {
			respondWithError(w, http.StatusBadRequest, "Quantity must be greater than 0")
			return
		}
	}

	order, err := h.orderService.CreateOrder(&request, user.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else if strings.Contains(err.Error(), "insufficient stock") {
			respondWithError(w, http.StatusConflict, err.Error())
		} else if strings.Contains(err.Error(), "not available") {
			respondWithError(w, http.StatusConflict, err.Error())
		} else {
			respondWithError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Order created successfully",
		Data:    order,
	})
}

// CreateOrderFromCart handles POST /orders/from-cart
func (h *OrderHandler) CreateOrderFromCart(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	order, err := h.orderService.CreateOrderFromCart(user.ID)
	if err != nil {
		if strings.Contains(err.Error(), "empty cart") {
			respondWithError(w, http.StatusBadRequest, err.Error())
		} else if strings.Contains(err.Error(), "not available") {
			respondWithError(w, http.StatusConflict, err.Error())
		} else if strings.Contains(err.Error(), "insufficient stock") {
			respondWithError(w, http.StatusConflict, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Order created successfully from cart",
		Data:    order,
	})
}

// GetOrder handles GET /orders/{id}
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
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

	order, err := h.orderService.GetOrder(orderID, user.ID)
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
		Data:    order,
	})
}

// GetUserOrders handles GET /orders
func (h *OrderHandler) GetUserOrders(w http.ResponseWriter, r *http.Request) {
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

	orders, err := h.orderService.GetOrdersByUser(user.ID, page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    orders,
	})
}

// CancelOrder handles POST /orders/{id}/cancel
func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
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

	err = h.orderService.CancelOrder(orderID, user.ID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else if strings.Contains(err.Error(), "cannot cancel") {
			respondWithError(w, http.StatusConflict, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Order cancelled successfully",
	})
}

// GetOrderStats handles GET /orders/stats
func (h *OrderHandler) GetOrderStats(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	stats, err := h.orderService.GetOrderStats(&user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// Admin handlers

// GetAllOrders handles GET /admin/orders
func (h *OrderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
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

	orders, err := h.orderService.GetAllOrders(page, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    orders,
	})
}

// GetOrdersByStatus handles GET /admin/orders/status/{status}
func (h *OrderHandler) GetOrdersByStatus(w http.ResponseWriter, r *http.Request) {
	// Extract status from path
	status := extractStatusFromPath(r.URL.Path, "/admin/orders/status/")
	if status == "" {
		respondWithError(w, http.StatusBadRequest, "Order status is required")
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

	orders, err := h.orderService.GetOrdersByStatus(status, page, limit)
	if err != nil {
		if strings.Contains(err.Error(), "invalid order status") {
			respondWithError(w, http.StatusBadRequest, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    orders,
	})
}

// UpdateOrderStatus handles PUT /admin/orders/{id}/status
func (h *OrderHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	// Extract order ID from path
	orderIDStr := extractIDFromPath(r.URL.Path, "/admin/orders/")
	if orderIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Order ID is required")
		return
	}

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var request models.UpdateOrderStatusRequest
	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Validate status
	if request.Status == "" {
		respondWithError(w, http.StatusBadRequest, "Order status is required")
		return
	}

	err = h.orderService.UpdateOrderStatus(orderID, request.Status, nil)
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
		Message: "Order status updated successfully",
	})
}

// GetAdminOrderStats handles GET /admin/orders/stats
func (h *OrderHandler) GetAdminOrderStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.orderService.GetOrderStats(nil)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// GetAdminOrder handles GET /admin/orders/{id}
func (h *OrderHandler) GetAdminOrder(w http.ResponseWriter, r *http.Request) {
	// Extract order ID from path
	orderIDStr := extractIDFromPath(r.URL.Path, "/admin/orders/")
	if orderIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Order ID is required")
		return
	}

	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	// For admin, we get the order without user restriction
	// We'll need to modify the service or use a different method
	// For now, let's create a simple implementation
	orders, err := h.orderService.GetAllOrders(1, 1000) // Get all orders and filter
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var foundOrder *models.OrderWithItems
	for _, order := range orders {
		if order.ID == orderID {
			foundOrder = &order
			break
		}
	}

	if foundOrder == nil {
		respondWithError(w, http.StatusNotFound, "Order not found")
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    foundOrder,
	})
}

// Helper functions

func extractStatusFromPath(path, prefix string) string {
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

// BulkUpdateOrderStatus handles PUT /admin/orders/bulk-status
func (h *OrderHandler) BulkUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	var request struct {
		OrderIDs []int  `json:"order_ids"`
		Status   string `json:"status"`
	}

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if len(request.OrderIDs) == 0 {
		respondWithError(w, http.StatusBadRequest, "No order IDs provided")
		return
	}

	if request.Status == "" {
		respondWithError(w, http.StatusBadRequest, "Status is required")
		return
	}

	var successCount int
	var errors []string

	for _, orderID := range request.OrderIDs {
		err := h.orderService.UpdateOrderStatus(orderID, request.Status, nil)
		if err != nil {
			errors = append(errors, err.Error())
		} else {
			successCount++
		}
	}

	response := map[string]interface{}{
		"success_count": successCount,
		"total_count":   len(request.OrderIDs),
		"errors":        errors,
	}

	if len(errors) > 0 {
		respondWithJSON(w, http.StatusPartialContent, models.APIResponse{
			Success: false,
			Message: "Some orders failed to update",
			Data:    response,
		})
	} else {
		respondWithJSON(w, http.StatusOK, models.APIResponse{
			Success: true,
			Message: "All orders updated successfully",
			Data:    response,
		})
	}
}