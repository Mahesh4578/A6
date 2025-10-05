package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/leelamahesh/A6/backend/internal/models"
)

type PostgresCartRepository struct {
	DB *sql.DB
}

func NewPostgresCartRepository(db *sql.DB) CartRepository {
	return &PostgresCartRepository{DB: db}
}

func (r *PostgresCartRepository) GetOrCreateCart(userID int) (*models.CartWithItems, error) {
	// First, try to get existing cart
	cart, err := r.getCartByUserID(userID)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	// If no cart exists, create one
	if cart == nil {
		cart, err = r.createCart(userID)
		if err != nil {
			return nil, err
		}
	}

	// Get cart items with product details
	cartWithItems, err := r.getCartWithItems(cart.ID)
	if err != nil {
		return nil, err
	}

	return cartWithItems, nil
}

func (r *PostgresCartRepository) getCartByUserID(userID int) (*models.Cart, error) {
	query := `SELECT id, user_id, created_at, updated_at FROM carts WHERE user_id = $1`
	
	var cart models.Cart
	err := r.DB.QueryRow(query, userID).Scan(
		&cart.ID, &cart.UserID, &cart.CreatedAt, &cart.UpdatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &cart, nil
}

func (r *PostgresCartRepository) createCart(userID int) (*models.Cart, error) {
	query := `
		INSERT INTO carts (user_id, created_at, updated_at) 
		VALUES ($1, $2, $3) 
		RETURNING id, user_id, created_at, updated_at`
	
	now := time.Now()
	var cart models.Cart
	
	err := r.DB.QueryRow(query, userID, now, now).Scan(
		&cart.ID, &cart.UserID, &cart.CreatedAt, &cart.UpdatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &cart, nil
}

func (r *PostgresCartRepository) getCartWithItems(cartID int) (*models.CartWithItems, error) {
	// Get cart details
	cartQuery := `SELECT id, user_id, created_at, updated_at FROM carts WHERE id = $1`
	var cart models.Cart
	
	err := r.DB.QueryRow(cartQuery, cartID).Scan(
		&cart.ID, &cart.UserID, &cart.CreatedAt, &cart.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Get cart items with product details
	itemsQuery := `
		SELECT 
			ci.id, ci.cart_id, ci.product_id, ci.quantity,
			p.id, p.name, p.description, p.price, p.category_id, p.sku, p.brand,
			p.stock_quantity, p.images, p.sizes, p.colors, p.weight, p.dimensions,
			p.is_featured, p.is_active, p.meta_title, p.meta_description, p.slug,
			p.created_at, p.updated_at
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		WHERE ci.cart_id = $1 AND p.is_active = true
		ORDER BY ci.id DESC`

	rows, err := r.DB.Query(itemsQuery, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.CartItemWithProduct
	var total float64

	for rows.Next() {
		var item models.CartItemWithProduct
		
		err := rows.Scan(
			&item.ID, &item.CartID, &item.ProductID, &item.Quantity,
			&item.Product.ID, &item.Product.Name, &item.Product.Description, 
			&item.Product.Price, &item.Product.CategoryID, &item.Product.SKU, 
			&item.Product.Brand, &item.Product.StockQuantity, &item.Product.Images, 
			&item.Product.Sizes, &item.Product.Colors, &item.Product.Weight, 
			&item.Product.Dimensions, &item.Product.IsFeatured, &item.Product.IsActive,
			&item.Product.MetaTitle, &item.Product.MetaDescription, &item.Product.Slug,
			&item.Product.CreatedAt, &item.Product.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Calculate subtotal for this item
		item.Subtotal = item.Product.Price * float64(item.Quantity)
		total += item.Subtotal

		items = append(items, item)
	}

	return &models.CartWithItems{
		Cart:  cart,
		Items: items,
		Total: total,
	}, nil
}

func (r *PostgresCartRepository) AddToCart(userID, productID, quantity int) error {
	// Get or create cart
	cart, err := r.getCartByUserID(userID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if cart == nil {
		cart, err = r.createCart(userID)
		if err != nil {
			return err
		}
	}

	// Check if item already exists in cart
	existingItem, err := r.getCartItem(cart.ID, productID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if existingItem != nil {
		// Update existing item quantity
		newQuantity := existingItem.Quantity + quantity
		return r.updateCartItemQuantity(existingItem.ID, newQuantity)
	} else {
		// Add new item to cart
		return r.addCartItem(cart.ID, productID, quantity)
	}
}

func (r *PostgresCartRepository) getCartItem(cartID, productID int) (*models.CartItem, error) {
	query := `SELECT id, cart_id, product_id, quantity FROM cart_items WHERE cart_id = $1 AND product_id = $2`
	
	var item models.CartItem
	err := r.DB.QueryRow(query, cartID, productID).Scan(
		&item.ID, &item.CartID, &item.ProductID, &item.Quantity,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &item, nil
}

func (r *PostgresCartRepository) addCartItem(cartID, productID, quantity int) error {
	query := `INSERT INTO cart_items (cart_id, product_id, quantity) VALUES ($1, $2, $3)`
	_, err := r.DB.Exec(query, cartID, productID, quantity)
	return err
}

func (r *PostgresCartRepository) updateCartItemQuantity(itemID, quantity int) error {
	query := `UPDATE cart_items SET quantity = $1 WHERE id = $2`
	_, err := r.DB.Exec(query, quantity, itemID)
	return err
}

func (r *PostgresCartRepository) UpdateCartItem(userID, productID, quantity int) error {
	// Get user's cart
	cart, err := r.getCartByUserID(userID)
	if err != nil {
		return fmt.Errorf("cart not found for user")
	}

	// Find the cart item
	item, err := r.getCartItem(cart.ID, productID)
	if err != nil {
		return fmt.Errorf("item not found in cart")
	}

	// Update quantity
	return r.updateCartItemQuantity(item.ID, quantity)
}

func (r *PostgresCartRepository) RemoveFromCart(userID, productID int) error {
	// Get user's cart
	cart, err := r.getCartByUserID(userID)
	if err != nil {
		return fmt.Errorf("cart not found for user")
	}

	// Remove the item
	query := `DELETE FROM cart_items WHERE cart_id = $1 AND product_id = $2`
	result, err := r.DB.Exec(query, cart.ID, productID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("item not found in cart")
	}

	return nil
}

func (r *PostgresCartRepository) ClearCart(userID int) error {
	// Get user's cart
	cart, err := r.getCartByUserID(userID)
	if err != nil {
		return fmt.Errorf("cart not found for user")
	}

	// Delete all cart items
	query := `DELETE FROM cart_items WHERE cart_id = $1`
	_, err = r.DB.Exec(query, cart.ID)
	return err
}

func (r *PostgresCartRepository) GetCartTotal(userID int) (float64, error) {
	// Get user's cart
	cart, err := r.getCartByUserID(userID)
	if err != nil {
		return 0, fmt.Errorf("cart not found for user")
	}

	// Calculate total
	query := `
		SELECT COALESCE(SUM(ci.quantity * p.price), 0)
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		WHERE ci.cart_id = $1 AND p.is_active = true`

	var total float64
	err = r.DB.QueryRow(query, cart.ID).Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}

// Additional utility methods

func (r *PostgresCartRepository) GetCartItemCount(userID int) (int, error) {
	// Get user's cart
	cart, err := r.getCartByUserID(userID)
	if err != nil {
		return 0, fmt.Errorf("cart not found for user")
	}

	// Count items
	query := `
		SELECT COALESCE(SUM(ci.quantity), 0)
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		WHERE ci.cart_id = $1 AND p.is_active = true`

	var count int
	err = r.DB.QueryRow(query, cart.ID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *PostgresCartRepository) ValidateCartItems(userID int) error {
	// Get cart with items
	cartWithItems, err := r.GetOrCreateCart(userID)
	if err != nil {
		return err
	}

	// Check stock availability for each item
	for _, item := range cartWithItems.Items {
		if item.Product.StockQuantity < item.Quantity {
			return fmt.Errorf("insufficient stock for product %s (available: %d, requested: %d)", 
				item.Product.Name, item.Product.StockQuantity, item.Quantity)
		}
	}

	return nil
}