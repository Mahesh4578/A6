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

type CartHandler struct {
	cartService services.CartService
}

func NewCartHandler(cartService services.CartService) *CartHandler {
	return &CartHandler{cartService: cartService}
}

// GetCart handles GET /cart
func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	cart, err := h.cartService.GetCart(user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    cart,
	})
}

// AddToCart handles POST /cart/items
func (h *CartHandler) AddToCart(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var request models.AddToCartRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Validate request
	if request.ProductID <= 0 {
		respondWithError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	if request.Quantity <= 0 {
		respondWithError(w, http.StatusBadRequest, "Quantity must be greater than 0")
		return
	}

	err = h.cartService.AddToCart(user.ID, request.ProductID, request.Quantity)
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

	// Get updated cart to return
	cart, err := h.cartService.GetCart(user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get updated cart")
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Item added to cart successfully",
		Data:    cart,
	})
}

// UpdateCartItem handles PUT /cart/items/{product_id}
func (h *CartHandler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Extract product ID from path
	productIDStr := extractIDFromPath(r.URL.Path, "/cart/items/")
	if productIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Product ID is required")
		return
	}

	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var request models.UpdateCartItemRequest
	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	// Validate request
	if request.Quantity < 0 {
		respondWithError(w, http.StatusBadRequest, "Quantity cannot be negative")
		return
	}

	err = h.cartService.UpdateCartItem(user.ID, productID, request.Quantity)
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

	// Get updated cart to return
	cart, err := h.cartService.GetCart(user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get updated cart")
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Cart item updated successfully",
		Data:    cart,
	})
}

// RemoveFromCart handles DELETE /cart/items/{product_id}
func (h *CartHandler) RemoveFromCart(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Extract product ID from path
	productIDStr := extractIDFromPath(r.URL.Path, "/cart/items/")
	if productIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Product ID is required")
		return
	}

	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	err = h.cartService.RemoveFromCart(user.ID, productID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	// Get updated cart to return
	cart, err := h.cartService.GetCart(user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get updated cart")
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Item removed from cart successfully",
		Data:    cart,
	})
}

// ClearCart handles DELETE /cart
func (h *CartHandler) ClearCart(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	err := h.cartService.ClearCart(user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Cart cleared successfully",
	})
}

// GetCartSummary handles GET /cart/summary
func (h *CartHandler) GetCartSummary(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Check if the cart service has GetCartSummary method
	// If not, we'll calculate it manually
	cart, err := h.cartService.GetCart(user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Calculate summary manually for now
	summary := &models.CartSummary{
		TotalItems:    len(cart.Items),
		TotalQuantity: 0,
		Subtotal:      cart.Total,
		Tax:           cart.Total * 0.1, // 10% tax
		Shipping:      0,                // Free shipping
	}

	for _, item := range cart.Items {
		summary.TotalQuantity += item.Quantity
	}

	summary.Total = summary.Subtotal + summary.Tax + summary.Shipping

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    summary,
	})
}

// GetCartItemCount handles GET /cart/count
func (h *CartHandler) GetCartItemCount(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	count, err := h.cartService.GetCartItemCount(user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"count": count,
		},
	})
}

// ValidateCart handles POST /cart/validate
func (h *CartHandler) ValidateCart(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	err := h.cartService.ValidateCartForCheckout(user.ID)
	if err != nil {
		respondWithJSON(w, http.StatusOK, models.APIResponse{
			Success: false,
			Message: "Cart validation failed",
			Error:   err.Error(),
		})
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Cart is valid for checkout",
	})
}

// BulkUpdateCart handles PUT /cart/bulk
func (h *CartHandler) BulkUpdateCart(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondWithError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var request struct {
		Items []struct {
			ProductID int `json:"product_id"`
			Quantity  int `json:"quantity"`
		} `json:"items"`
	}

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var errors []string
	var updated []map[string]interface{}

	// Process each item
	for _, item := range request.Items {
		if item.ProductID <= 0 {
			errors = append(errors, "Invalid product ID")
			continue
		}

		err := h.cartService.UpdateCartItem(user.ID, item.ProductID, item.Quantity)
		if err != nil {
			errors = append(errors, err.Error())
		} else {
			updated = append(updated, map[string]interface{}{
				"product_id": item.ProductID,
				"quantity":   item.Quantity,
				"status":     "updated",
			})
		}
	}

	// Get updated cart
	cart, err := h.cartService.GetCart(user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get updated cart")
		return
	}

	response := map[string]interface{}{
		"updated_items": updated,
		"errors":        errors,
		"cart":          cart,
	}

	if len(errors) > 0 {
		respondWithJSON(w, http.StatusPartialContent, models.APIResponse{
			Success: false,
			Message: "Some items failed to update",
			Data:    response,
		})
	} else {
		respondWithJSON(w, http.StatusOK, models.APIResponse{
			Success: true,
			Message: "All items updated successfully",
			Data:    response,
		})
	}
}