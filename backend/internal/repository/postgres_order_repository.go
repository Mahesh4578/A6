package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/leelamahesh/A6/backend/internal/models"
)

type PostgresOrderRepository struct {
	DB *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) OrderRepository {
	return &PostgresOrderRepository{DB: db}
}

func (r *PostgresOrderRepository) CreateOrder(orderReq *models.CreateOrderRequest, userID int) (*models.OrderWithItems, error) {
	// Start transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Calculate total
	var total float64
	for _, item := range orderReq.Items {
		// Get product price
		var price float64
		err := tx.QueryRow("SELECT price FROM products WHERE id = $1", item.ProductID).Scan(&price)
		if err != nil {
			return nil, fmt.Errorf("failed to get product price: %v", err)
		}
		total += price * float64(item.Quantity)
	}

	// Create order
	now := time.Now()
	orderQuery := `
		INSERT INTO orders (user_id, status, total, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5) 
		RETURNING id`

	var orderID int
	err = tx.QueryRow(orderQuery, userID, models.OrderStatusPending, total, now, now).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %v", err)
	}

	// Create order items
	var orderItems []models.OrderItemWithProduct
	for _, item := range orderReq.Items {
		// Get product details
		var product models.Product
		productQuery := `
			SELECT id, name, description, price, category_id, sku, brand, stock_quantity,
				   images, sizes, colors, weight, dimensions, is_featured, is_active,
				   meta_title, meta_description, slug, created_at, updated_at
			FROM products WHERE id = $1`

		err := tx.QueryRow(productQuery, item.ProductID).Scan(
			&product.ID, &product.Name, &product.Description, &product.Price, &product.CategoryID,
			&product.SKU, &product.Brand, &product.StockQuantity, &product.Images, &product.Sizes,
			&product.Colors, &product.Weight, &product.Dimensions, &product.IsFeatured, &product.IsActive,
			&product.MetaTitle, &product.MetaDescription, &product.Slug, &product.CreatedAt, &product.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to get product details: %v", err)
		}

		// Check stock availability
		if product.StockQuantity < item.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %s (available: %d, requested: %d)", 
				product.Name, product.StockQuantity, item.Quantity)
		}

		// Insert order item
		itemQuery := `
			INSERT INTO order_items (order_id, product_id, quantity, price) 
			VALUES ($1, $2, $3, $4) 
			RETURNING id`

		var itemID int
		err = tx.QueryRow(itemQuery, orderID, item.ProductID, item.Quantity, product.Price).Scan(&itemID)
		if err != nil {
			return nil, fmt.Errorf("failed to create order item: %v", err)
		}

		// Update product stock
		updateStockQuery := `UPDATE products SET stock_quantity = stock_quantity - $1 WHERE id = $2`
		_, err = tx.Exec(updateStockQuery, item.Quantity, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to update product stock: %v", err)
		}

		// Create order item with product
		orderItem := models.OrderItemWithProduct{
			OrderItem: models.OrderItem{
				ID:        itemID,
				OrderID:   orderID,
				ProductID: item.ProductID,
				Quantity:  item.Quantity,
				Price:     product.Price,
			},
			Product: product,
		}
		orderItems = append(orderItems, orderItem)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Return order with items
	order := &models.OrderWithItems{
		Order: models.Order{
			ID:        orderID,
			UserID:    userID,
			Status:    models.OrderStatusPending,
			Total:     total,
			CreatedAt: now,
			UpdatedAt: now,
		},
		Items: orderItems,
	}

	return order, nil
}

func (r *PostgresOrderRepository) GetOrderByID(id int) (*models.OrderWithItems, error) {
	// Get order details
	orderQuery := `SELECT id, user_id, status, total, created_at, updated_at FROM orders WHERE id = $1`
	var order models.Order

	err := r.DB.QueryRow(orderQuery, id).Scan(
		&order.ID, &order.UserID, &order.Status, &order.Total, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Get order items with product details
	itemsQuery := `
		SELECT 
			oi.id, oi.order_id, oi.product_id, oi.quantity, oi.price,
			p.id, p.name, p.description, p.price, p.category_id, p.sku, p.brand,
			p.stock_quantity, p.images, p.sizes, p.colors, p.weight, p.dimensions,
			p.is_featured, p.is_active, p.meta_title, p.meta_description, p.slug,
			p.created_at, p.updated_at
		FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		WHERE oi.order_id = $1
		ORDER BY oi.id`

	rows, err := r.DB.Query(itemsQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.OrderItemWithProduct
	for rows.Next() {
		var item models.OrderItemWithProduct

		err := rows.Scan(
			&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.Price,
			&item.Product.ID, &item.Product.Name, &item.Product.Description,
			&item.Product.Price, &item.Product.CategoryID, &item.Product.SKU, &item.Product.Brand,
			&item.Product.StockQuantity, &item.Product.Images, &item.Product.Sizes, &item.Product.Colors,
			&item.Product.Weight, &item.Product.Dimensions, &item.Product.IsFeatured, &item.Product.IsActive,
			&item.Product.MetaTitle, &item.Product.MetaDescription, &item.Product.Slug,
			&item.Product.CreatedAt, &item.Product.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return &models.OrderWithItems{
		Order: order,
		Items: items,
	}, nil
}

func (r *PostgresOrderRepository) GetOrdersByUserID(userID int, page, limit int) ([]models.OrderWithItems, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Get orders for user
	ordersQuery := `
		SELECT id, user_id, status, total, created_at, updated_at 
		FROM orders 
		WHERE user_id = $1 
		ORDER BY created_at DESC 
		LIMIT $2 OFFSET $3`

	rows, err := r.DB.Query(ordersQuery, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.OrderWithItems
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID, &order.UserID, &order.Status, &order.Total, &order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Get items for this order
		orderWithItems, err := r.GetOrderByID(order.ID)
		if err != nil {
			continue // Skip this order if we can't get items
		}

		orders = append(orders, *orderWithItems)
	}

	return orders, nil
}

func (r *PostgresOrderRepository) UpdateOrderStatus(id int, status string) error {
	query := `UPDATE orders SET status = $1, updated_at = $2 WHERE id = $3`
	result, err := r.DB.Exec(query, status, time.Now(), id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("order with id %d not found", id)
	}

	return nil
}

func (r *PostgresOrderRepository) GetAllOrders(page, limit int) ([]models.OrderWithItems, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Get all orders
	ordersQuery := `
		SELECT id, user_id, status, total, created_at, updated_at 
		FROM orders 
		ORDER BY created_at DESC 
		LIMIT $1 OFFSET $2`

	rows, err := r.DB.Query(ordersQuery, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.OrderWithItems
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID, &order.UserID, &order.Status, &order.Total, &order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Get items for this order
		orderWithItems, err := r.GetOrderByID(order.ID)
		if err != nil {
			continue // Skip this order if we can't get items
		}

		orders = append(orders, *orderWithItems)
	}

	return orders, nil
}

func (r *PostgresOrderRepository) GetOrdersByStatus(status string, page, limit int) ([]models.OrderWithItems, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Get orders by status
	ordersQuery := `
		SELECT id, user_id, status, total, created_at, updated_at 
		FROM orders 
		WHERE status = $1 
		ORDER BY created_at DESC 
		LIMIT $2 OFFSET $3`

	rows, err := r.DB.Query(ordersQuery, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.OrderWithItems
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID, &order.UserID, &order.Status, &order.Total, &order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Get items for this order
		orderWithItems, err := r.GetOrderByID(order.ID)
		if err != nil {
			continue // Skip this order if we can't get items
		}

		orders = append(orders, *orderWithItems)
	}

	return orders, nil
}

func (r *PostgresOrderRepository) GetOrderStats(userID *int) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// Base query conditions
	whereClause := ""
	args := []interface{}{}
	
	if userID != nil {
		whereClause = "WHERE user_id = $1"
		args = append(args, *userID)
	}

	// Total orders
	var totalOrders int
	totalQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders %s", whereClause)
	err := r.DB.QueryRow(totalQuery, args...).Scan(&totalOrders)
	if err != nil {
		return nil, err
	}
	stats["total_orders"] = totalOrders

	// Total revenue
	var totalRevenue float64
	revenueQuery := fmt.Sprintf("SELECT COALESCE(SUM(total), 0) FROM orders %s", whereClause)
	err = r.DB.QueryRow(revenueQuery, args...).Scan(&totalRevenue)
	if err != nil {
		return nil, err
	}
	stats["total_revenue"] = totalRevenue

	// Orders by status
	statusQuery := fmt.Sprintf(`
		SELECT status, COUNT(*) 
		FROM orders %s 
		GROUP BY status`, whereClause)
	
	rows, err := r.DB.Query(statusQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ordersByStatus := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		err := rows.Scan(&status, &count)
		if err != nil {
			continue
		}
		ordersByStatus[status] = count
	}
	stats["orders_by_status"] = ordersByStatus

	// Average order value
	if totalOrders > 0 {
		stats["average_order_value"] = totalRevenue / float64(totalOrders)
	} else {
		stats["average_order_value"] = 0
	}

	return stats, nil
}