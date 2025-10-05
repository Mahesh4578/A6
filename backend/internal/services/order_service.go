package services

import (
	"fmt"

	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/repository"
)

type OrderService interface {
	CreateOrder(orderReq *models.CreateOrderRequest, userID int) (*models.OrderWithItems, error)
	CreateOrderFromCart(userID int) (*models.OrderWithItems, error)
	GetOrder(orderID int, userID int) (*models.OrderWithItems, error)
	GetOrdersByUser(userID int, page, limit int) ([]models.OrderWithItems, error)
	UpdateOrderStatus(orderID int, status string, userID *int) error
	GetAllOrders(page, limit int) ([]models.OrderWithItems, error)
	GetOrdersByStatus(status string, page, limit int) ([]models.OrderWithItems, error)
	GetOrderStats(userID *int) (map[string]interface{}, error)
	CancelOrder(orderID int, userID int) error
	ValidateOrderStatus(status string) error
}

type orderService struct {
	orderRepo   repository.OrderRepository
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository
}

func NewOrderService(orderRepo repository.OrderRepository, cartRepo repository.CartRepository, productRepo repository.ProductRepository) OrderService {
	return &orderService{
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (s *orderService) CreateOrder(orderReq *models.CreateOrderRequest, userID int) (*models.OrderWithItems, error) {
	// Validate input
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}

	if len(orderReq.Items) == 0 {
		return nil, fmt.Errorf("order must contain at least one item")
	}

	// Validate each item
	for _, item := range orderReq.Items {
		if item.ProductID <= 0 {
			return nil, fmt.Errorf("invalid product ID: %d", item.ProductID)
		}
		if item.Quantity <= 0 {
			return nil, fmt.Errorf("quantity must be greater than 0")
		}

		// Validate product exists and is active
		product, err := s.productRepo.GetProductByID(item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product with ID %d not found", item.ProductID)
		}

		if !product.IsActive {
			return nil, fmt.Errorf("product %s is not available", product.Name)
		}

		// Check stock availability
		if product.StockQuantity < item.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %s (available: %d, requested: %d)", 
				product.Name, product.StockQuantity, item.Quantity)
		}
	}

	// Create the order
	return s.orderRepo.CreateOrder(orderReq, userID)
}

func (s *orderService) CreateOrderFromCart(userID int) (*models.OrderWithItems, error) {
	// Validate input
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}

	// Get user's cart
	cart, err := s.cartRepo.GetOrCreateCart(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %v", err)
	}

	// Check if cart is empty
	if len(cart.Items) == 0 {
		return nil, fmt.Errorf("cannot create order from empty cart")
	}

	// Validate cart items before creating order
	for _, cartItem := range cart.Items {
		// Re-validate product availability and stock
		product, err := s.productRepo.GetProductByID(cartItem.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product %s is no longer available", cartItem.Product.Name)
		}

		if !product.IsActive {
			return nil, fmt.Errorf("product %s is no longer available", product.Name)
		}

		if product.StockQuantity < cartItem.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %s (available: %d, in cart: %d)", 
				product.Name, product.StockQuantity, cartItem.Quantity)
		}
	}

	// Convert cart items to order items
	var orderItems []models.CreateOrderItemRequest
	for _, cartItem := range cart.Items {
		orderItems = append(orderItems, models.CreateOrderItemRequest{
			ProductID: cartItem.ProductID,
			Quantity:  cartItem.Quantity,
		})
	}

	// Create order request
	orderReq := &models.CreateOrderRequest{
		Items: orderItems,
	}

	// Create the order
	order, err := s.orderRepo.CreateOrder(orderReq, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %v", err)
	}

	// Clear the cart after successful order creation
	err = s.cartRepo.ClearCart(userID)
	if err != nil {
		// Log the error but don't fail the order creation
		// The order was created successfully, cart clearing is secondary
	}

	return order, nil
}

func (s *orderService) GetOrder(orderID int, userID int) (*models.OrderWithItems, error) {
	// Validate input
	if orderID <= 0 {
		return nil, fmt.Errorf("invalid order ID: %d", orderID)
	}
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}

	// Get the order
	order, err := s.orderRepo.GetOrderByID(orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %v", err)
	}

	// Check if the order belongs to the user
	if order.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	return order, nil
}

func (s *orderService) GetOrdersByUser(userID int, page, limit int) ([]models.OrderWithItems, error) {
	// Validate input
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

	return s.orderRepo.GetOrdersByUserID(userID, page, limit)
}

func (s *orderService) UpdateOrderStatus(orderID int, status string, userID *int) error {
	// Validate input
	if orderID <= 0 {
		return fmt.Errorf("invalid order ID: %d", orderID)
	}

	// Validate status
	if err := s.ValidateOrderStatus(status); err != nil {
		return err
	}

	// If userID is provided, check if the order belongs to the user
	if userID != nil {
		order, err := s.orderRepo.GetOrderByID(orderID)
		if err != nil {
			return fmt.Errorf("order not found: %v", err)
		}

		if order.UserID != *userID {
			return fmt.Errorf("order not found")
		}

		// Users can only cancel their own orders
		if status != models.OrderStatusCancelled {
			return fmt.Errorf("users can only cancel orders")
		}

		// Check if order can be cancelled
		if order.Status == models.OrderStatusDelivered || order.Status == models.OrderStatusCancelled {
			return fmt.Errorf("cannot cancel order with status: %s", order.Status)
		}
	}

	return s.orderRepo.UpdateOrderStatus(orderID, status)
}

func (s *orderService) GetAllOrders(page, limit int) ([]models.OrderWithItems, error) {
	// Set default pagination values
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	return s.orderRepo.GetAllOrders(page, limit)
}

func (s *orderService) GetOrdersByStatus(status string, page, limit int) ([]models.OrderWithItems, error) {
	// Validate status
	if err := s.ValidateOrderStatus(status); err != nil {
		return nil, err
	}

	// Set default pagination values
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	return s.orderRepo.GetOrdersByStatus(status, page, limit)
}

func (s *orderService) GetOrderStats(userID *int) (map[string]interface{}, error) {
	return s.orderRepo.GetOrderStats(userID)
}

func (s *orderService) CancelOrder(orderID int, userID int) error {
	// Validate input
	if orderID <= 0 {
		return fmt.Errorf("invalid order ID: %d", orderID)
	}
	if userID <= 0 {
		return fmt.Errorf("invalid user ID: %d", userID)
	}

	// Get the order to check ownership and status
	order, err := s.orderRepo.GetOrderByID(orderID)
	if err != nil {
		return fmt.Errorf("order not found: %v", err)
	}

	// Check ownership
	if order.UserID != userID {
		return fmt.Errorf("order not found")
	}

	// Check if order can be cancelled
	if order.Status == models.OrderStatusDelivered {
		return fmt.Errorf("cannot cancel delivered order")
	}

	if order.Status == models.OrderStatusCancelled {
		return fmt.Errorf("order is already cancelled")
	}

	// Update order status to cancelled
	return s.orderRepo.UpdateOrderStatus(orderID, models.OrderStatusCancelled)
}

func (s *orderService) ValidateOrderStatus(status string) error {
	validStatuses := []string{
		models.OrderStatusPending,
		models.OrderStatusProcessing,
		models.OrderStatusShipped,
		models.OrderStatusDelivered,
		models.OrderStatusCancelled,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return nil
		}
	}

	return fmt.Errorf("invalid order status: %s", status)
}

// Additional utility methods

// GetOrderSummary returns a summary for dashboard
func (s *orderService) GetOrderSummary(userID *int) (*models.OrderSummary, error) {
	stats, err := s.GetOrderStats(userID)
	if err != nil {
		return nil, err
	}

	ordersByStatus, ok := stats["orders_by_status"].(map[string]int)
	if !ok {
		ordersByStatus = make(map[string]int)
	}

	summary := &models.OrderSummary{
		TotalOrders:       stats["total_orders"].(int),
		TotalRevenue:      stats["total_revenue"].(float64),
		AverageOrderValue: stats["average_order_value"].(float64),
		PendingOrders:     ordersByStatus[models.OrderStatusPending],
		ProcessingOrders:  ordersByStatus[models.OrderStatusProcessing],
		ShippedOrders:     ordersByStatus[models.OrderStatusShipped],
		DeliveredOrders:   ordersByStatus[models.OrderStatusDelivered],
		CancelledOrders:   ordersByStatus[models.OrderStatusCancelled],
	}

	return summary, nil
}

// ValidateOrderTransition validates if an order status transition is allowed
func (s *orderService) ValidateOrderTransition(currentStatus, newStatus string) error {
	// Define allowed transitions
	allowedTransitions := map[string][]string{
		models.OrderStatusPending:    {models.OrderStatusProcessing, models.OrderStatusCancelled},
		models.OrderStatusProcessing: {models.OrderStatusShipped, models.OrderStatusCancelled},
		models.OrderStatusShipped:    {models.OrderStatusDelivered},
		models.OrderStatusDelivered:  {}, // No transitions allowed from delivered
		models.OrderStatusCancelled:  {}, // No transitions allowed from cancelled
	}

	allowedNext, exists := allowedTransitions[currentStatus]
	if !exists {
		return fmt.Errorf("unknown current status: %s", currentStatus)
	}

	for _, allowed := range allowedNext {
		if newStatus == allowed {
			return nil
		}
	}

	return fmt.Errorf("invalid status transition from %s to %s", currentStatus, newStatus)
}

// GetRecentOrders returns recent orders for dashboard
func (s *orderService) GetRecentOrders(limit int, userID *int) ([]models.OrderWithItems, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	if userID != nil {
		return s.orderRepo.GetOrdersByUserID(*userID, 1, limit)
	}

	return s.orderRepo.GetAllOrders(1, limit)
}