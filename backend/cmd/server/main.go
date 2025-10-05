package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"

	"github.com/leelamahesh/A6/backend/internal/handlers"
	"github.com/leelamahesh/A6/backend/internal/middleware"
	"github.com/leelamahesh/A6/backend/internal/repository"
	"github.com/leelamahesh/A6/backend/internal/router"
	"github.com/leelamahesh/A6/backend/internal/services"
	"github.com/leelamahesh/A6/backend/internal/utils"
)

func main() {
	// Database connection - use environment variables or defaults
	host := getEnvOrDefault("DB_HOST", "localhost")
	port := getEnvOrDefault("DB_PORT", "5432")
	user := getEnvOrDefault("DB_USER", "ecommerce_user")
	password := getEnvOrDefault("DB_PASSWORD", "ecommerce_password")
	dbname := getEnvOrDefault("DB_NAME", "ecommerce_db")
	
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)
		
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Check the connection
	err = db.Ping()
	if err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Println("Successfully connected to the database")
	
	// Run database migrations
	migrationDir := "migrations"
	if err := utils.RunMigrations(db, migrationDir); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize repositories
	userRepo := repository.NewPostgresUserRepository(db)
	productRepo := repository.NewPostgresProductRepository(db)
	categoryRepo := repository.NewPostgresCategoryRepository(db)
	cartRepo := repository.NewPostgresCartRepository(db)
	orderRepo := repository.NewPostgresOrderRepository(db)
	paymentRepo := repository.NewPostgresPaymentRepository(db)
	adminRepo := repository.NewPostgresAdminRepository(db)
	
	// Payment gateway configuration
	razorpayKey := getEnvOrDefault("RAZORPAY_KEY", "rzp_test_key")
	razorpaySecret := getEnvOrDefault("RAZORPAY_SECRET", "rzp_test_secret")
	
	// Initialize services
	userService := services.NewUserService(userRepo)
	productService := services.NewProductService(productRepo, categoryRepo)
	categoryService := services.NewCategoryService(categoryRepo)
	cartService := services.NewCartService(cartRepo, productRepo)
	orderService := services.NewOrderService(orderRepo, cartRepo, productRepo)
	paymentService := services.NewPaymentService(paymentRepo, orderRepo, razorpayKey, razorpaySecret)
	adminService := services.NewAdminService(adminRepo, userRepo, productRepo, orderRepo, paymentRepo)
	
	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userService)
	productHandler := handlers.NewProductHandler(productService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	cartHandler := handlers.NewCartHandler(cartService)
	orderHandler := handlers.NewOrderHandler(orderService)
	paymentHandler := handlers.NewPaymentHandler(paymentService)
	adminHandler := handlers.NewAdminHandler(adminService)

	// Create custom router
	r := router.NewRouter()

	// Apply middleware chain to routes
	registerHandler := middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(authHandler.Register)
	
	loginHandler := middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(authHandler.Login)

	// Authentication Routes
	r.POST("/register", registerHandler)
	r.POST("/login", loginHandler)
	
	// Public Product Routes (no authentication required)
	r.GET("/products/search", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(productHandler.SearchProducts))
	
	r.GET("/products/featured", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(productHandler.GetFeaturedProducts))
	
	r.GET("/products/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(productHandler.GetProduct))
	
	r.GET("/products/slug/{slug}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(productHandler.GetProductBySlug))
	
	// Public Category Routes (no authentication required)
	r.GET("/categories", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(categoryHandler.GetAllCategories))
	
	r.GET("/categories/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(categoryHandler.GetCategory))
	
	r.GET("/categories/search", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(categoryHandler.SearchCategories))
	
	// Admin Product Routes (require admin authentication)
	r.POST("/admin/products", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(productHandler.CreateProduct))
	
	r.PUT("/admin/products/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(productHandler.UpdateProduct))
	
	r.DELETE("/admin/products/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(productHandler.DeleteProduct))
	
	r.PATCH("/admin/products/{id}/stock", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(productHandler.UpdateStock))
	
	r.GET("/admin/products/low-stock", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(productHandler.GetLowStockProducts))
	
	// Admin Category Routes (require admin authentication)
	r.POST("/admin/categories", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(categoryHandler.CreateCategory))
	
	r.PUT("/admin/categories/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(categoryHandler.UpdateCategory))
	
	r.DELETE("/admin/categories/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(categoryHandler.DeleteCategory))
	
	r.GET("/admin/categories/stats", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(categoryHandler.GetCategoryStats))
	
	r.POST("/admin/categories/bulk", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(categoryHandler.HandleCategoryBulkOperations))
	
	// Cart Routes (require authentication)
	r.GET("/cart", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(cartHandler.GetCart))
	
	r.POST("/cart/items", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(cartHandler.AddToCart))
	
	r.PUT("/cart/items/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(cartHandler.UpdateCartItem))
	
	r.DELETE("/cart/items/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(cartHandler.RemoveFromCart))
	
	r.DELETE("/cart", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(cartHandler.ClearCart))
	
	r.GET("/cart/summary", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(cartHandler.GetCartSummary))
	
	r.GET("/cart/count", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(cartHandler.GetCartItemCount))
	
	r.POST("/cart/validate", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(cartHandler.ValidateCart))
	
	r.PUT("/cart/bulk", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(cartHandler.BulkUpdateCart))
	
	// Order Routes (require authentication)
	r.POST("/orders", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(orderHandler.CreateOrder))
	
	r.POST("/orders/from-cart", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(orderHandler.CreateOrderFromCart))
	
	r.GET("/orders", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(orderHandler.GetUserOrders))
	
	r.GET("/orders/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(orderHandler.GetOrder))
	
	r.POST("/orders/{id}/cancel", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(orderHandler.CancelOrder))
	
	r.GET("/orders/stats", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(orderHandler.GetOrderStats))
	
	// Admin Order Routes (require admin authentication)
	r.GET("/admin/orders", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(orderHandler.GetAllOrders))
	
	r.GET("/admin/orders/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(orderHandler.GetAdminOrder))
	
	r.GET("/admin/orders/status/{status}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(orderHandler.GetOrdersByStatus))
	
	r.PUT("/admin/orders/{id}/status", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(orderHandler.UpdateOrderStatus))
	
	r.GET("/admin/orders/stats", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(orderHandler.GetAdminOrderStats))
	
	r.PUT("/admin/orders/bulk-status", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(orderHandler.BulkUpdateOrderStatus))
	
	// Payment Routes (require authentication)
	r.POST("/payments", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(paymentHandler.CreatePayment))
	
	r.GET("/payments", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(paymentHandler.GetUserPayments))
	
	r.GET("/payments/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(paymentHandler.GetPayment))
	
	r.GET("/orders/{id}/payments", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(paymentHandler.GetOrderPayments))
	
	r.GET("/payments/stats", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(paymentHandler.GetPaymentStats))
	
	// Razorpay Routes
	r.POST("/payments/razorpay/orders", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAuth,
	)(paymentHandler.CreateRazorpayOrder))
	
	r.POST("/payments/razorpay/verify", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(paymentHandler.VerifyRazorpayPayment))
	
	r.POST("/payments/razorpay/webhook", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
	)(paymentHandler.HandleRazorpayWebhook))
	
	// Public Payment Routes (no authentication required)
	r.GET("/payments/methods", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
	)(paymentHandler.GetPaymentMethods))
	
	// Admin Payment Routes (require admin authentication)
	r.GET("/admin/payments", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(paymentHandler.GetAllPayments))
	
	r.GET("/admin/payments/{id}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(paymentHandler.GetAdminPayment))
	
	r.GET("/admin/payments/stats", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(paymentHandler.GetAdminPaymentStats))
	
	r.PUT("/admin/payments/{id}/status", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(paymentHandler.UpdatePaymentStatus))
	
	r.POST("/admin/payments/{id}/refund", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(paymentHandler.ProcessRefund))

	// Admin Dashboard Routes (require admin authentication)
	r.GET("/admin/dashboard/stats", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetDashboardStats))

	r.GET("/admin/dashboard/comprehensive", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetComprehensiveDashboard))

	// Admin Reports Routes
	r.GET("/admin/reports/sales", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetSalesReport))

	r.GET("/admin/reports/performance", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetPerformanceReport))

	// Admin Analytics Routes
	r.GET("/admin/analytics/top-products", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetTopSellingProducts))

	r.GET("/admin/analytics/user-growth", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetUserGrowthStats))

	r.GET("/admin/analytics/revenue", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetRevenueStats))

	r.GET("/admin/analytics/category-performance", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetCategoryPerformance))

	r.GET("/admin/analytics/summary", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetAnalyticsSummary))

	// Admin Insights Routes
	r.GET("/admin/insights/business", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetBusinessInsights))

	r.GET("/admin/insights/marketing", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetMarketingMetrics))

	r.GET("/admin/insights/operational", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetOperationalMetrics))

	// Admin Inventory and System Routes
	r.GET("/admin/inventory/alerts", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetInventoryAlerts))

	r.GET("/admin/system/health", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetSystemHealth))

	// Admin Management Routes
	r.GET("/admin/orders/recent", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetRecentOrders))

	r.POST("/admin/bulk-operations", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.HandleBulkOperations))

	r.GET("/admin/actions/recent", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.GetAdminActions))

	// Admin Export Routes
	r.GET("/admin/export/{type}", middleware.Chain(
		middleware.ErrorLoggingMiddleware,
		middleware.LoggingMiddleware,
		middleware.CORSMiddleware,
		middleware.RequireAdmin,
	)(adminHandler.ExportData))

	// Server
	srv := &http.Server{
		Handler:      r, // Use our custom router
		Addr:         "127.0.0.1:8080",
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Println("Starting server on :8080")
	log.Fatal(srv.ListenAndServe())
}

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}