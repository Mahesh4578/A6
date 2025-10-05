package services

import (
	"fmt"
	"time"

	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/repository"
)

type AdminService interface {
	GetDashboardStats() (*models.AdminDashboardStats, error)
	GetSalesReport(days int) ([]models.SalesReport, error)
	GetTopSellingProducts(limit int) ([]models.TopSellingProduct, error)
	GetRecentOrders(limit int) ([]models.OrderWithItems, error)
	GetUserGrowthStats(days int) ([]map[string]interface{}, error)
	GetRevenueStats(days int) ([]map[string]interface{}, error)
	GetCategoryPerformance() ([]map[string]interface{}, error)
	GetInventoryAlerts() ([]map[string]interface{}, error)
	GetSystemHealth() (map[string]interface{}, error)
	GetComprehensiveDashboard() (*ComprehensiveDashboard, error)
}

type adminService struct {
	adminRepo    repository.AdminRepository
	userRepo     repository.UserRepository
	productRepo  repository.ProductRepository
	orderRepo    repository.OrderRepository
	paymentRepo  repository.PaymentRepository
}

// ComprehensiveDashboard represents a complete dashboard view
type ComprehensiveDashboard struct {
	Overview         *models.AdminDashboardStats     `json:"overview"`
	SalesChart       []models.SalesReport            `json:"sales_chart"`
	RevenueChart     []map[string]interface{}        `json:"revenue_chart"`
	UserGrowth       []map[string]interface{}        `json:"user_growth"`
	TopProducts      []models.TopSellingProduct      `json:"top_products"`
	RecentOrders     []models.OrderWithItems         `json:"recent_orders"`
	CategoryStats    []map[string]interface{}        `json:"category_stats"`
	InventoryAlerts  []map[string]interface{}        `json:"inventory_alerts"`
	SystemHealth     map[string]interface{}          `json:"system_health"`
	LastUpdated      time.Time                       `json:"last_updated"`
}

func NewAdminService(adminRepo repository.AdminRepository, userRepo repository.UserRepository, productRepo repository.ProductRepository, orderRepo repository.OrderRepository, paymentRepo repository.PaymentRepository) AdminService {
	return &adminService{
		adminRepo:   adminRepo,
		userRepo:    userRepo,
		productRepo: productRepo,
		orderRepo:   orderRepo,
		paymentRepo: paymentRepo,
	}
}

func (s *adminService) GetDashboardStats() (*models.AdminDashboardStats, error) {
	return s.adminRepo.GetDashboardStats()
}

func (s *adminService) GetSalesReport(days int) ([]models.SalesReport, error) {
	if days <= 0 {
		days = 30 // Default to 30 days
	}
	if days > 365 {
		days = 365 // Maximum 1 year
	}

	return s.adminRepo.GetSalesReport(days)
}

func (s *adminService) GetTopSellingProducts(limit int) ([]models.TopSellingProduct, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50 // Maximum 50 products
	}

	return s.adminRepo.GetTopSellingProducts(limit)
}

func (s *adminService) GetRecentOrders(limit int) ([]models.OrderWithItems, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100 // Maximum 100 orders
	}

	return s.adminRepo.GetRecentOrders(limit)
}

func (s *adminService) GetUserGrowthStats(days int) ([]map[string]interface{}, error) {
	if days <= 0 {
		days = 30
	}
	if days > 365 {
		days = 365
	}

	return s.adminRepo.GetUserGrowthStats(days)
}

func (s *adminService) GetRevenueStats(days int) ([]map[string]interface{}, error) {
	if days <= 0 {
		days = 30
	}
	if days > 365 {
		days = 365
	}

	return s.adminRepo.GetRevenueStats(days)
}

func (s *adminService) GetCategoryPerformance() ([]map[string]interface{}, error) {
	return s.adminRepo.GetCategoryPerformance()
}

func (s *adminService) GetInventoryAlerts() ([]map[string]interface{}, error) {
	products, err := s.adminRepo.GetInventoryAlerts()
	if err != nil {
		return nil, err
	}

	// Convert []models.Product to []map[string]interface{}
	alerts := make([]map[string]interface{}, len(products))
	for i, product := range products {
		alerts[i] = map[string]interface{}{
			"id":          product.ID,
			"name":        product.Name,
			"sku":         product.SKU,
			"stock":       product.StockQuantity,
			"price":       product.Price,
			"category_id": product.CategoryID,
			"created_at":  product.CreatedAt,
			"updated_at":  product.UpdatedAt,
		}
	}

	return alerts, nil
}

func (s *adminService) GetSystemHealth() (map[string]interface{}, error) {
	return s.adminRepo.GetSystemHealth()
}

func (s *adminService) GetComprehensiveDashboard() (*ComprehensiveDashboard, error) {
	dashboard := &ComprehensiveDashboard{
		LastUpdated: time.Now(),
	}

	// Get overview stats
	overview, err := s.GetDashboardStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboard stats: %v", err)
	}
	dashboard.Overview = overview

	// Get sales chart (last 30 days)
	salesChart, err := s.GetSalesReport(30)
	if err != nil {
		return nil, fmt.Errorf("failed to get sales report: %v", err)
	}
	dashboard.SalesChart = salesChart

	// Get revenue chart (last 30 days)
	revenueChart, err := s.GetRevenueStats(30)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue stats: %v", err)
	}
	dashboard.RevenueChart = revenueChart

	// Get user growth (last 30 days)
	userGrowth, err := s.GetUserGrowthStats(30)
	if err != nil {
		return nil, fmt.Errorf("failed to get user growth stats: %v", err)
	}
	dashboard.UserGrowth = userGrowth

	// Get top products (top 10)
	topProducts, err := s.GetTopSellingProducts(10)
	if err != nil {
		return nil, fmt.Errorf("failed to get top selling products: %v", err)
	}
	dashboard.TopProducts = topProducts

	// Get recent orders (last 10)
	recentOrders, err := s.GetRecentOrders(10)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent orders: %v", err)
	}
	dashboard.RecentOrders = recentOrders

	// Get category performance
	categoryStats, err := s.GetCategoryPerformance()
	if err != nil {
		return nil, fmt.Errorf("failed to get category performance: %v", err)
	}
	dashboard.CategoryStats = categoryStats

	// Get inventory alerts
	inventoryAlerts, err := s.GetInventoryAlerts()
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory alerts: %v", err)
	}
	dashboard.InventoryAlerts = inventoryAlerts

	// Get system health
	systemHealth, err := s.GetSystemHealth()
	if err != nil {
		return nil, fmt.Errorf("failed to get system health: %v", err)
	}
	dashboard.SystemHealth = systemHealth

	return dashboard, nil
}

// Additional utility methods for admin operations

// GetBusinessInsights provides business intelligence data
func (s *adminService) GetBusinessInsights() (*BusinessInsights, error) {
	insights := &BusinessInsights{}

	// Get dashboard stats first
	stats, err := s.GetDashboardStats()
	if err != nil {
		return nil, err
	}

	// Calculate key metrics
	insights.TotalRevenue = stats.TotalRevenue
	insights.TotalOrders = stats.TotalOrders
	insights.TotalCustomers = stats.TotalUsers
	insights.TotalProducts = stats.TotalProducts

	// Calculate average order value
	if stats.TotalOrders > 0 {
		insights.AverageOrderValue = stats.TotalRevenue / float64(stats.TotalOrders)
	}

	// Get conversion insights (this would need more detailed tracking)
	insights.ConversionRate = 0.05 // Placeholder - 5% conversion rate

	// Calculate customer lifetime value (simplified)
	if stats.TotalUsers > 0 {
		insights.CustomerLifetimeValue = stats.TotalRevenue / float64(stats.TotalUsers)
	}

	// Get growth rates (comparing last 30 days to previous 30 days)
	// This would need more complex queries in a real implementation
	insights.RevenueGrowthRate = 0.15     // Placeholder - 15% growth
	insights.OrderGrowthRate = 0.12       // Placeholder - 12% growth
	insights.CustomerGrowthRate = 0.08    // Placeholder - 8% growth

	return insights, nil
}

// GetMarketingMetrics provides marketing-related analytics
func (s *adminService) GetMarketingMetrics() (*MarketingMetrics, error) {
	metrics := &MarketingMetrics{}

	// Get category performance for marketing insights
	categoryPerf, err := s.GetCategoryPerformance()
	if err != nil {
		return nil, err
	}

	// Find best performing categories
	if len(categoryPerf) > 0 {
		metrics.TopCategory = categoryPerf[0]["category_name"].(string)
		metrics.TopCategoryRevenue = categoryPerf[0]["revenue"].(float64)
	}

	// Get top selling products for marketing focus
	topProducts, err := s.GetTopSellingProducts(5)
	if err != nil {
		return nil, err
	}

	for _, product := range topProducts {
		metrics.TopProductNames = append(metrics.TopProductNames, product.Name)
	}

	// Calculate product performance metrics
	if len(topProducts) > 0 {
		metrics.BestSellerRevenue = topProducts[0].Revenue
		metrics.BestSellerUnits = topProducts[0].TotalSold
	}

	return metrics, nil
}

// GetOperationalMetrics provides operations-related analytics
func (s *adminService) GetOperationalMetrics() (*OperationalMetrics, error) {
	metrics := &OperationalMetrics{}

	// Get inventory alerts
	alerts, err := s.GetInventoryAlerts()
	if err != nil {
		return nil, err
	}

	// Count alert levels
	for _, alert := range alerts {
		switch alert["alert_level"].(string) {
		case "out_of_stock":
			metrics.OutOfStockItems++
		case "critical":
			metrics.CriticalStockItems++
		case "low":
			metrics.LowStockItems++
		}
	}

	metrics.TotalInventoryAlerts = len(alerts)

	// Get order status distribution
	stats, err := s.GetDashboardStats()
	if err != nil {
		return nil, err
	}

	metrics.PendingOrders = stats.PendingOrders
	// Other order statuses would need additional queries

	return metrics, nil
}

// BusinessInsights represents key business intelligence metrics
type BusinessInsights struct {
	TotalRevenue            float64 `json:"total_revenue"`
	TotalOrders             int     `json:"total_orders"`
	TotalCustomers          int     `json:"total_customers"`
	TotalProducts           int     `json:"total_products"`
	AverageOrderValue       float64 `json:"average_order_value"`
	ConversionRate          float64 `json:"conversion_rate"`
	CustomerLifetimeValue   float64 `json:"customer_lifetime_value"`
	RevenueGrowthRate       float64 `json:"revenue_growth_rate"`
	OrderGrowthRate         float64 `json:"order_growth_rate"`
	CustomerGrowthRate      float64 `json:"customer_growth_rate"`
}

// MarketingMetrics represents marketing-related analytics
type MarketingMetrics struct {
	TopCategory         string   `json:"top_category"`
	TopCategoryRevenue  float64  `json:"top_category_revenue"`
	TopProductNames     []string `json:"top_product_names"`
	BestSellerRevenue   float64  `json:"best_seller_revenue"`
	BestSellerUnits     int      `json:"best_seller_units"`
}

// OperationalMetrics represents operations-related analytics
type OperationalMetrics struct {
	TotalInventoryAlerts int `json:"total_inventory_alerts"`
	OutOfStockItems      int `json:"out_of_stock_items"`
	CriticalStockItems   int `json:"critical_stock_items"`
	LowStockItems        int `json:"low_stock_items"`
	PendingOrders        int `json:"pending_orders"`
	ProcessingOrders     int `json:"processing_orders"`
	ShippedOrders        int `json:"shipped_orders"`
}

// GetPerformanceReport generates a comprehensive performance report
func (s *adminService) GetPerformanceReport(days int) (*PerformanceReport, error) {
	if days <= 0 {
		days = 30
	}

	report := &PerformanceReport{
		Period: fmt.Sprintf("Last %d days", days),
		GeneratedAt: time.Now(),
	}

	// Get sales data
	salesData, err := s.GetSalesReport(days)
	if err != nil {
		return nil, err
	}

	// Calculate totals
	for _, sale := range salesData {
		report.TotalOrders += sale.Orders
		report.TotalRevenue += sale.Revenue
		report.TotalProductsSold += sale.Products
	}

	// Calculate averages
	if len(salesData) > 0 {
		report.AverageOrdersPerDay = float64(report.TotalOrders) / float64(len(salesData))
		report.AverageRevenuePerDay = report.TotalRevenue / float64(len(salesData))
	}

	if report.TotalOrders > 0 {
		report.AverageOrderValue = report.TotalRevenue / float64(report.TotalOrders)
	}

	// Get top products for the period
	topProducts, err := s.GetTopSellingProducts(10)
	if err != nil {
		return nil, err
	}
	report.TopProducts = topProducts

	return report, nil
}

// PerformanceReport represents a comprehensive performance analysis
type PerformanceReport struct {
	Period               string                    `json:"period"`
	GeneratedAt          time.Time                 `json:"generated_at"`
	TotalOrders          int                       `json:"total_orders"`
	TotalRevenue         float64                   `json:"total_revenue"`
	TotalProductsSold    int                       `json:"total_products_sold"`
	AverageOrdersPerDay  float64                   `json:"average_orders_per_day"`
	AverageRevenuePerDay float64                   `json:"average_revenue_per_day"`
	AverageOrderValue    float64                   `json:"average_order_value"`
	TopProducts          []models.TopSellingProduct `json:"top_products"`
}