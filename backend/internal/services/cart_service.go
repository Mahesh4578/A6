package services

import (
	"fmt"

	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/repository"
)

type CartService interface {
	GetCart(userID int) (*models.CartWithItems, error)
	AddToCart(userID, productID, quantity int) error
	UpdateCartItem(userID, productID, quantity int) error
	RemoveFromCart(userID, productID int) error
	ClearCart(userID int) error
	GetCartTotal(userID int) (float64, error)
	GetCartItemCount(userID int) (int, error)
	ValidateCartForCheckout(userID int) error
}

type cartService struct {
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository
}

func NewCartService(cartRepo repository.CartRepository, productRepo repository.ProductRepository) CartService {
	return &cartService{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (s *cartService) GetCart(userID int) (*models.CartWithItems, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}

	return s.cartRepo.GetOrCreateCart(userID)
}

func (s *cartService) AddToCart(userID, productID, quantity int) error {
	// Validate input
	if userID <= 0 {
		return fmt.Errorf("invalid user ID: %d", userID)
	}
	if productID <= 0 {
		return fmt.Errorf("invalid product ID: %d", productID)
	}
	if quantity <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}

	// Validate product exists and is active
	product, err := s.productRepo.GetProductByID(productID)
	if err != nil {
		return fmt.Errorf("product not found: %v", err)
	}

	if !product.IsActive {
		return fmt.Errorf("product is not available")
	}

	// Check stock availability
	if product.StockQuantity < quantity {
		return fmt.Errorf("insufficient stock (available: %d, requested: %d)", 
			product.StockQuantity, quantity)
	}

	// Get current cart to check existing quantity
	cart, err := s.cartRepo.GetOrCreateCart(userID)
	if err != nil {
		return fmt.Errorf("failed to get cart: %v", err)
	}

	// Check if adding this quantity would exceed stock
	currentQuantity := 0
	for _, item := range cart.Items {
		if item.ProductID == productID {
			currentQuantity = item.Quantity
			break
		}
	}

	totalQuantity := currentQuantity + quantity
	if product.StockQuantity < totalQuantity {
		return fmt.Errorf("insufficient stock (available: %d, current in cart: %d, adding: %d)", 
			product.StockQuantity, currentQuantity, quantity)
	}

	// Add to cart
	return s.cartRepo.AddToCart(userID, productID, quantity)
}

func (s *cartService) UpdateCartItem(userID, productID, quantity int) error {
	// Validate input
	if userID <= 0 {
		return fmt.Errorf("invalid user ID: %d", userID)
	}
	if productID <= 0 {
		return fmt.Errorf("invalid product ID: %d", productID)
	}

	// If quantity is 0, remove the item
	if quantity == 0 {
		return s.RemoveFromCart(userID, productID)
	}

	if quantity < 0 {
		return fmt.Errorf("quantity cannot be negative")
	}

	// Validate product exists and is active
	product, err := s.productRepo.GetProductByID(productID)
	if err != nil {
		return fmt.Errorf("product not found: %v", err)
	}

	if !product.IsActive {
		return fmt.Errorf("product is not available")
	}

	// Check stock availability
	if product.StockQuantity < quantity {
		return fmt.Errorf("insufficient stock (available: %d, requested: %d)", 
			product.StockQuantity, quantity)
	}

	// Update cart item
	return s.cartRepo.UpdateCartItem(userID, productID, quantity)
}

func (s *cartService) RemoveFromCart(userID, productID int) error {
	// Validate input
	if userID <= 0 {
		return fmt.Errorf("invalid user ID: %d", userID)
	}
	if productID <= 0 {
		return fmt.Errorf("invalid product ID: %d", productID)
	}

	return s.cartRepo.RemoveFromCart(userID, productID)
}

func (s *cartService) ClearCart(userID int) error {
	// Validate input
	if userID <= 0 {
		return fmt.Errorf("invalid user ID: %d", userID)
	}

	return s.cartRepo.ClearCart(userID)
}

func (s *cartService) GetCartTotal(userID int) (float64, error) {
	// Validate input
	if userID <= 0 {
		return 0, fmt.Errorf("invalid user ID: %d", userID)
	}

	return s.cartRepo.GetCartTotal(userID)
}

func (s *cartService) GetCartItemCount(userID int) (int, error) {
	// Validate input
	if userID <= 0 {
		return 0, fmt.Errorf("invalid user ID: %d", userID)
	}

	return s.cartRepo.GetCartItemCount(userID)
}

func (s *cartService) ValidateCartForCheckout(userID int) error {
	// Validate input
	if userID <= 0 {
		return fmt.Errorf("invalid user ID: %d", userID)
	}

	// Get cart with items
	cart, err := s.cartRepo.GetOrCreateCart(userID)
	if err != nil {
		return fmt.Errorf("failed to get cart: %v", err)
	}

	// Check if cart is empty
	if len(cart.Items) == 0 {
		return fmt.Errorf("cart is empty")
	}

	// Validate each item
	for _, item := range cart.Items {
		// Check if product still exists and is active
		product, err := s.productRepo.GetProductByID(item.ProductID)
		if err != nil {
			return fmt.Errorf("product %s is no longer available", item.Product.Name)
		}

		if !product.IsActive {
			return fmt.Errorf("product %s is no longer available", product.Name)
		}

		// Check stock availability
		if product.StockQuantity < item.Quantity {
			return fmt.Errorf("insufficient stock for product %s (available: %d, in cart: %d)", 
				product.Name, product.StockQuantity, item.Quantity)
		}

		// Check if price has changed (optional - could be a warning instead)
		if product.Price != item.Product.Price {
			// You might want to handle this differently - update cart or just warn
			// For now, we'll allow it but could add a flag to indicate price changes
		}
	}

	return nil
}

// Additional utility methods

// GetCartSummary returns a summary of the cart for checkout
func (s *cartService) GetCartSummary(userID int) (*models.CartSummary, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}

	cart, err := s.cartRepo.GetOrCreateCart(userID)
	if err != nil {
		return nil, err
	}

	// Calculate summary
	summary := &models.CartSummary{
		TotalItems:    len(cart.Items),
		TotalQuantity: 0,
		Subtotal:      cart.Total,
		// Tax and shipping would be calculated here based on business rules
		Tax:      cart.Total * 0.1, // 10% tax for example
		Shipping: 0,                // Free shipping for example
	}

	for _, item := range cart.Items {
		summary.TotalQuantity += item.Quantity
	}

	// Calculate total with tax and shipping
	summary.Total = summary.Subtotal + summary.Tax + summary.Shipping

	return summary, nil
}

// TransferCartItems transfers items from one user's cart to another (for guest to user conversion)
func (s *cartService) TransferCartItems(fromUserID, toUserID int) error {
	if fromUserID <= 0 || toUserID <= 0 {
		return fmt.Errorf("invalid user IDs")
	}

	// Get source cart
	sourceCart, err := s.cartRepo.GetOrCreateCart(fromUserID)
	if err != nil {
		return err
	}

	// Transfer each item
	for _, item := range sourceCart.Items {
		err = s.AddToCart(toUserID, item.ProductID, item.Quantity)
		if err != nil {
			// Log error but continue with other items
			continue
		}
	}

	// Clear source cart
	return s.ClearCart(fromUserID)
}

// ValidateCartItem validates a single cart item
func (s *cartService) ValidateCartItem(userID, productID, quantity int) error {
	if userID <= 0 {
		return fmt.Errorf("invalid user ID: %d", userID)
	}
	if productID <= 0 {
		return fmt.Errorf("invalid product ID: %d", productID)
	}
	if quantity <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}

	// Validate product
	product, err := s.productRepo.GetProductByID(productID)
	if err != nil {
		return fmt.Errorf("product not found: %v", err)
	}

	if !product.IsActive {
		return fmt.Errorf("product is not available")
	}

	if product.StockQuantity < quantity {
		return fmt.Errorf("insufficient stock (available: %d, requested: %d)", 
			product.StockQuantity, quantity)
	}

	return nil
}