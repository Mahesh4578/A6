package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/leelamahesh/A6/backend/internal/models"
)

type PostgresAdminRepository struct {
	DB *sql.DB
}

func NewPostgresAdminRepository(db *sql.DB) AdminRepository {
	return &PostgresAdminRepository{DB: db}
}

func (r *PostgresAdminRepository) GetDashboardStats() (*models.AdminDashboardStats, error) {
	stats := &models.AdminDashboardStats{}

	// Total users
	err := r.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&stats.TotalUsers)
	if err != nil {
		return nil, fmt.Errorf("failed to get total users: %v", err)
	}

	// Total products
	err = r.DB.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = true").Scan(&stats.TotalProducts)
	if err != nil {
		return nil, fmt.Errorf("failed to get total products: %v", err)
	}

	// Total orders
	err = r.DB.QueryRow("SELECT COUNT(*) FROM orders").Scan(&stats.TotalOrders)
	if err != nil {
		return nil, fmt.Errorf("failed to get total orders: %v", err)
	}

	// Total revenue
	err = r.DB.QueryRow("SELECT COALESCE(SUM(total), 0) FROM orders WHERE status != 'cancelled'").Scan(&stats.TotalRevenue)
	if err != nil {
		return nil, fmt.Errorf("failed to get total revenue: %v", err)
	}

	// Pending orders
	err = r.DB.QueryRow("SELECT COUNT(*) FROM orders WHERE status = 'pending'").Scan(&stats.PendingOrders)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending orders: %v", err)
	}

	// Low stock products (stock <= 10)
	err = r.DB.QueryRow("SELECT COUNT(*) FROM products WHERE stock_quantity <= 10 AND is_active = true").Scan(&stats.LowStockProducts)
	if err != nil {
		return nil, fmt.Errorf("failed to get low stock products: %v", err)
	}

	// Unread notifications (this would typically be admin-specific notifications)
	// For now, we'll use a placeholder since we don't have admin notifications implemented
	stats.UnreadNotifications = 0

	return stats, nil
}

func (r *PostgresAdminRepository) GetSalesReport(days int) ([]models.SalesReport, error) {
	if days <= 0 {
		days = 30 // Default to 30 days
	}

	query := `
		SELECT 
			DATE(created_at) as date,
			COUNT(*) as orders,
			COALESCE(SUM(total), 0) as revenue,
			COALESCE(SUM(
				(SELECT COUNT(*) FROM order_items WHERE order_id = orders.id)
			), 0) as products_sold
		FROM orders 
		WHERE created_at >= CURRENT_DATE - INTERVAL '%d days'
			AND status != 'cancelled'
		GROUP BY DATE(created_at)
		ORDER BY date DESC
		LIMIT %d`

	formattedQuery := fmt.Sprintf(query, days, days)
	
	rows, err := r.DB.Query(formattedQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get sales report: %v", err)
	}
	defer rows.Close()

	var reports []models.SalesReport
	for rows.Next() {
		var report models.SalesReport
		err := rows.Scan(&report.Date, &report.Orders, &report.Revenue, &report.Products)
		if err != nil {
			return nil, fmt.Errorf("failed to scan sales report: %v", err)
		}
		reports = append(reports, report)
	}

	return reports, nil
}

func (r *PostgresAdminRepository) GetTopSellingProducts(limit int) ([]models.TopSellingProduct, error) {
	if limit <= 0 {
		limit = 10
	}

	query := `
		SELECT 
			p.id, p.name, p.description, p.price, p.category_id, p.sku, p.brand,
			p.stock_quantity, p.images, p.sizes, p.colors, p.weight, p.dimensions,
			p.is_featured, p.is_active, p.meta_title, p.meta_description, p.slug,
			p.created_at, p.updated_at,
			COALESCE(SUM(oi.quantity), 0) as total_sold,
			COALESCE(SUM(oi.quantity * oi.price), 0) as revenue
		FROM products p
		LEFT JOIN order_items oi ON p.id = oi.product_id
		LEFT JOIN orders o ON oi.order_id = o.id AND o.status != 'cancelled'
		WHERE p.is_active = true
		GROUP BY p.id, p.name, p.description, p.price, p.category_id, p.sku, p.brand,
				 p.stock_quantity, p.images, p.sizes, p.colors, p.weight, p.dimensions,
				 p.is_featured, p.is_active, p.meta_title, p.meta_description, p.slug,
				 p.created_at, p.updated_at
		ORDER BY total_sold DESC, revenue DESC
		LIMIT $1`

	rows, err := r.DB.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top selling products: %v", err)
	}
	defer rows.Close()

	var products []models.TopSellingProduct
	for rows.Next() {
		var product models.TopSellingProduct
		err := rows.Scan(
			&product.ID, &product.Name, &product.Description, &product.Price, 
			&product.CategoryID, &product.SKU, &product.Brand, &product.StockQuantity,
			&product.Images, &product.Sizes, &product.Colors, &product.Weight, 
			&product.Dimensions, &product.IsFeatured, &product.IsActive,
			&product.MetaTitle, &product.MetaDescription, &product.Slug,
			&product.CreatedAt, &product.UpdatedAt, &product.TotalSold, &product.Revenue,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan top selling product: %v", err)
		}
		products = append(products, product)
	}

	return products, nil
}

func (r *PostgresAdminRepository) GetRecentOrders(limit int) ([]models.OrderWithItems, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Get recent orders
	orderQuery := `
		SELECT id, user_id, status, total, created_at, updated_at 
		FROM orders 
		ORDER BY created_at DESC 
		LIMIT $1`

	rows, err := r.DB.Query(orderQuery, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent orders: %v", err)
	}
	defer rows.Close()

	var orders []models.OrderWithItems
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID, &order.UserID, &order.Status, &order.Total, 
			&order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %v", err)
		}

		// Get items for this order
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

		itemRows, err := r.DB.Query(itemsQuery, order.ID)
		if err != nil {
			continue // Skip this order if we can't get items
		}

		var items []models.OrderItemWithProduct
		for itemRows.Next() {
			var item models.OrderItemWithProduct
			err := itemRows.Scan(
				&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.Price,
				&item.Product.ID, &item.Product.Name, &item.Product.Description,
				&item.Product.Price, &item.Product.CategoryID, &item.Product.SKU, 
				&item.Product.Brand, &item.Product.StockQuantity, &item.Product.Images, 
				&item.Product.Sizes, &item.Product.Colors, &item.Product.Weight, 
				&item.Product.Dimensions, &item.Product.IsFeatured, &item.Product.IsActive,
				&item.Product.MetaTitle, &item.Product.MetaDescription, &item.Product.Slug,
				&item.Product.CreatedAt, &item.Product.UpdatedAt,
			)
			if err != nil {
				continue
			}
			items = append(items, item)
		}
		itemRows.Close()

		orders = append(orders, models.OrderWithItems{
			Order: order,
			Items: items,
		})
	}

	return orders, nil
}

func (r *PostgresAdminRepository) GetUserGrowthStats(days int) ([]map[string]interface{}, error) {
	if days <= 0 {
		days = 30
	}

	query := `
		SELECT 
			DATE(created_at) as date,
			COUNT(*) as new_users
		FROM users 
		WHERE created_at >= CURRENT_DATE - INTERVAL '%d days'
		GROUP BY DATE(created_at)
		ORDER BY date DESC
		LIMIT %d`

	formattedQuery := fmt.Sprintf(query, days, days)
	
	rows, err := r.DB.Query(formattedQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get user growth stats: %v", err)
	}
	defer rows.Close()

	var stats []map[string]interface{}
	for rows.Next() {
		var date time.Time
		var newUsers int
		
		err := rows.Scan(&date, &newUsers)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user growth stats: %v", err)
		}

		stats = append(stats, map[string]interface{}{
			"date":      date,
			"new_users": newUsers,
		})
	}

	return stats, nil
}

func (r *PostgresAdminRepository) GetRevenueStats(days int) ([]map[string]interface{}, error) {
	if days <= 0 {
		days = 30
	}

	query := `
		SELECT 
			DATE(created_at) as date,
			COALESCE(SUM(total), 0) as revenue,
			COUNT(*) as orders
		FROM orders 
		WHERE created_at >= CURRENT_DATE - INTERVAL '%d days'
			AND status != 'cancelled'
		GROUP BY DATE(created_at)
		ORDER BY date DESC
		LIMIT %d`

	formattedQuery := fmt.Sprintf(query, days, days)
	
	rows, err := r.DB.Query(formattedQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue stats: %v", err)
	}
	defer rows.Close()

	var stats []map[string]interface{}
	for rows.Next() {
		var date time.Time
		var revenue float64
		var orders int
		
		err := rows.Scan(&date, &revenue, &orders)
		if err != nil {
			return nil, fmt.Errorf("failed to scan revenue stats: %v", err)
		}

		stats = append(stats, map[string]interface{}{
			"date":    date,
			"revenue": revenue,
			"orders":  orders,
		})
	}

	return stats, nil
}

// Additional utility methods for admin dashboard

func (r *PostgresAdminRepository) GetCategoryPerformance() ([]map[string]interface{}, error) {
	query := `
		SELECT 
			c.id,
			c.name,
			COUNT(DISTINCT p.id) as total_products,
			COUNT(DISTINCT CASE WHEN p.is_active = true THEN p.id END) as active_products,
			COALESCE(SUM(oi.quantity), 0) as total_sold,
			COALESCE(SUM(oi.quantity * oi.price), 0) as revenue
		FROM categories c
		LEFT JOIN products p ON c.id = p.category_id
		LEFT JOIN order_items oi ON p.id = oi.product_id
		LEFT JOIN orders o ON oi.order_id = o.id AND o.status != 'cancelled'
		GROUP BY c.id, c.name
		ORDER BY revenue DESC`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get category performance: %v", err)
	}
	defer rows.Close()

	var performance []map[string]interface{}
	for rows.Next() {
		var categoryID int
		var categoryName string
		var totalProducts, activeProducts, totalSold int
		var revenue float64

		err := rows.Scan(&categoryID, &categoryName, &totalProducts, 
			&activeProducts, &totalSold, &revenue)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category performance: %v", err)
		}

		performance = append(performance, map[string]interface{}{
			"category_id":      categoryID,
			"category_name":    categoryName,
			"total_products":   totalProducts,
			"active_products":  activeProducts,
			"total_sold":       totalSold,
			"revenue":          revenue,
		})
	}

	return performance, nil
}

func (r *PostgresAdminRepository) GetInventoryAlerts() ([]models.Product, error) {
	query := `
		SELECT 
			p.id, p.name, p.description, p.price, p.category_id, p.sku, p.brand,
			p.stock_quantity, p.images, p.sizes, p.colors, p.weight, p.dimensions,
			p.is_featured, p.is_active, p.meta_title, p.meta_description, p.slug,
			p.created_at, p.updated_at
		FROM products p
		WHERE p.is_active = true 
			AND p.stock_quantity <= 10
		ORDER BY p.stock_quantity ASC, p.name ASC`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory alerts: %v", err)
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var product models.Product
		err := rows.Scan(
			&product.ID, &product.Name, &product.Description, &product.Price, 
			&product.CategoryID, &product.SKU, &product.Brand, &product.StockQuantity,
			&product.Images, &product.Sizes, &product.Colors, &product.Weight, 
			&product.Dimensions, &product.IsFeatured, &product.IsActive,
			&product.MetaTitle, &product.MetaDescription, &product.Slug,
			&product.CreatedAt, &product.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan inventory alert: %v", err)
		}
		products = append(products, product)
	}

	return products, nil
}

func (r *PostgresAdminRepository) GetSystemHealth() (map[string]interface{}, error) {
	health := make(map[string]interface{})

	// Database connection status
	err := r.DB.Ping()
	health["database_status"] = err == nil

	// Get some basic metrics
	var totalUsers, totalProducts, totalOrders int
	
	r.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	r.DB.QueryRow("SELECT COUNT(*) FROM products").Scan(&totalProducts)
	r.DB.QueryRow("SELECT COUNT(*) FROM orders").Scan(&totalOrders)

	health["total_users"] = totalUsers
	health["total_products"] = totalProducts
	health["total_orders"] = totalOrders
	health["timestamp"] = time.Now()

	return health, nil
}