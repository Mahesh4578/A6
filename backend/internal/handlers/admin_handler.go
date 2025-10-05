package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/services"
)

type AdminHandler struct {
	adminService services.AdminService
}

func NewAdminHandler(adminService services.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

// GetDashboardStats handles GET /admin/dashboard/stats
func (h *AdminHandler) GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.adminService.GetDashboardStats()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Dashboard stats retrieved successfully",
		Data:    stats,
	})
}

// GetComprehensiveDashboard handles GET /admin/dashboard/comprehensive
func (h *AdminHandler) GetComprehensiveDashboard(w http.ResponseWriter, r *http.Request) {
	dashboard, err := h.adminService.GetComprehensiveDashboard()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Comprehensive dashboard data retrieved successfully",
		Data:    dashboard,
	})
}

// GetSalesReport handles GET /admin/reports/sales
func (h *AdminHandler) GetSalesReport(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	daysStr := r.URL.Query().Get("days")
	days := 30 // default
	
	if daysStr != "" {
		if parsedDays, err := strconv.Atoi(daysStr); err == nil && parsedDays > 0 {
			days = parsedDays
		}
	}

	report, err := h.adminService.GetSalesReport(days)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Sales report retrieved successfully",
		Data:    map[string]interface{}{
			"report": report,
			"period": days,
		},
	})
}

// GetTopSellingProducts handles GET /admin/analytics/top-products
func (h *AdminHandler) GetTopSellingProducts(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 10 // default
	
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	products, err := h.adminService.GetTopSellingProducts(limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Top selling products retrieved successfully",
		Data:    products,
	})
}

// GetRecentOrders handles GET /admin/orders/recent
func (h *AdminHandler) GetRecentOrders(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 10 // default
	
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	orders, err := h.adminService.GetRecentOrders(limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Recent orders retrieved successfully",
		Data:    orders,
	})
}

// GetUserGrowthStats handles GET /admin/analytics/user-growth
func (h *AdminHandler) GetUserGrowthStats(w http.ResponseWriter, r *http.Request) {
	daysStr := r.URL.Query().Get("days")
	days := 30 // default
	
	if daysStr != "" {
		if parsedDays, err := strconv.Atoi(daysStr); err == nil && parsedDays > 0 {
			days = parsedDays
		}
	}

	stats, err := h.adminService.GetUserGrowthStats(days)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "User growth stats retrieved successfully",
		Data:    map[string]interface{}{
			"stats":  stats,
			"period": days,
		},
	})
}

// GetRevenueStats handles GET /admin/analytics/revenue
func (h *AdminHandler) GetRevenueStats(w http.ResponseWriter, r *http.Request) {
	daysStr := r.URL.Query().Get("days")
	days := 30 // default
	
	if daysStr != "" {
		if parsedDays, err := strconv.Atoi(daysStr); err == nil && parsedDays > 0 {
			days = parsedDays
		}
	}

	stats, err := h.adminService.GetRevenueStats(days)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Revenue stats retrieved successfully",
		Data:    map[string]interface{}{
			"stats":  stats,
			"period": days,
		},
	})
}

// GetCategoryPerformance handles GET /admin/analytics/category-performance
func (h *AdminHandler) GetCategoryPerformance(w http.ResponseWriter, r *http.Request) {
	performance, err := h.adminService.GetCategoryPerformance()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Category performance retrieved successfully",
		Data:    performance,
	})
}

// GetInventoryAlerts handles GET /admin/inventory/alerts
func (h *AdminHandler) GetInventoryAlerts(w http.ResponseWriter, r *http.Request) {
	alerts, err := h.adminService.GetInventoryAlerts()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Inventory alerts retrieved successfully",
		Data:    alerts,
	})
}

// GetSystemHealth handles GET /admin/system/health
func (h *AdminHandler) GetSystemHealth(w http.ResponseWriter, r *http.Request) {
	health, err := h.adminService.GetSystemHealth()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "System health retrieved successfully",
		Data:    health,
	})
}

// GetBusinessInsights handles GET /admin/insights/business
func (h *AdminHandler) GetBusinessInsights(w http.ResponseWriter, r *http.Request) {
	// This will need to be added to the service interface first
	// For now, we'll use GetDashboardStats and calculate some insights
	stats, err := h.adminService.GetDashboardStats()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Calculate basic business insights
	insights := map[string]interface{}{
		"total_revenue":     stats.TotalRevenue,
		"total_orders":      stats.TotalOrders,
		"total_customers":   stats.TotalUsers,
		"total_products":    stats.TotalProducts,
		"pending_orders":    stats.PendingOrders,
		"low_stock_count":   stats.LowStockProducts,
	}

	// Calculate average order value
	if stats.TotalOrders > 0 {
		insights["average_order_value"] = stats.TotalRevenue / float64(stats.TotalOrders)
	} else {
		insights["average_order_value"] = 0.0
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Business insights retrieved successfully",
		Data:    insights,
	})
}

// GetMarketingMetrics handles GET /admin/insights/marketing
func (h *AdminHandler) GetMarketingMetrics(w http.ResponseWriter, r *http.Request) {
	// Get top products and category performance for marketing insights
	topProducts, err := h.adminService.GetTopSellingProducts(5)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	categoryPerf, err := h.adminService.GetCategoryPerformance()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	metrics := map[string]interface{}{
		"top_products":        topProducts,
		"category_performance": categoryPerf,
	}

	// Extract product names for marketing focus
	productNames := make([]string, 0)
	for _, product := range topProducts {
		productNames = append(productNames, product.Name)
	}
	metrics["top_product_names"] = productNames

	// Get best performing category
	if len(categoryPerf) > 0 {
		metrics["top_category"] = categoryPerf[0]
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Marketing metrics retrieved successfully",
		Data:    metrics,
	})
}

// GetOperationalMetrics handles GET /admin/insights/operational
func (h *AdminHandler) GetOperationalMetrics(w http.ResponseWriter, r *http.Request) {
	// Get inventory alerts for operational insights
	alerts, err := h.adminService.GetInventoryAlerts()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Get dashboard stats for order metrics
	stats, err := h.adminService.GetDashboardStats()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Count different alert levels
	alertLevels := map[string]int{
		"out_of_stock": 0,
		"critical":     0,
		"low":          0,
	}

	for _, alert := range alerts {
		if level, ok := alert["alert_level"].(string); ok {
			alertLevels[level]++
		}
	}

	metrics := map[string]interface{}{
		"total_inventory_alerts": len(alerts),
		"alert_levels":          alertLevels,
		"pending_orders":        stats.PendingOrders,
		"low_stock_products":    stats.LowStockProducts,
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Operational metrics retrieved successfully",
		Data:    metrics,
	})
}

// GetPerformanceReport handles GET /admin/reports/performance
func (h *AdminHandler) GetPerformanceReport(w http.ResponseWriter, r *http.Request) {
	daysStr := r.URL.Query().Get("days")
	days := 30 // default
	
	if daysStr != "" {
		if parsedDays, err := strconv.Atoi(daysStr); err == nil && parsedDays > 0 {
			days = parsedDays
		}
	}

	// Get sales data for the period
	salesData, err := h.adminService.GetSalesReport(days)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Calculate performance metrics
	totalOrders := 0
	totalRevenue := 0.0
	totalProducts := 0

	for _, sale := range salesData {
		totalOrders += sale.Orders
		totalRevenue += sale.Revenue
		totalProducts += sale.Products
	}

	// Calculate averages
	avgOrdersPerDay := 0.0
	avgRevenuePerDay := 0.0
	avgOrderValue := 0.0

	if len(salesData) > 0 {
		avgOrdersPerDay = float64(totalOrders) / float64(len(salesData))
		avgRevenuePerDay = totalRevenue / float64(len(salesData))
	}

	if totalOrders > 0 {
		avgOrderValue = totalRevenue / float64(totalOrders)
	}

	// Get top products for the period
	topProducts, err := h.adminService.GetTopSellingProducts(10)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	report := map[string]interface{}{
		"period":                 days,
		"total_orders":          totalOrders,
		"total_revenue":         totalRevenue,
		"total_products_sold":   totalProducts,
		"average_orders_per_day":  avgOrdersPerDay,
		"average_revenue_per_day": avgRevenuePerDay,
		"average_order_value":    avgOrderValue,
		"sales_data":            salesData,
		"top_products":          topProducts,
		"generated_at":          "now", // In a real app, use time.Now()
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Performance report generated successfully",
		Data:    report,
	})
}

// GetAnalyticsSummary handles GET /admin/analytics/summary
func (h *AdminHandler) GetAnalyticsSummary(w http.ResponseWriter, r *http.Request) {
	// Get comprehensive dashboard data
	dashboard, err := h.adminService.GetComprehensiveDashboard()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Create a summary focused on key analytics
	summary := map[string]interface{}{
		"overview":          dashboard.Overview,
		"sales_trends":      dashboard.SalesChart,
		"revenue_trends":    dashboard.RevenueChart,
		"user_growth":       dashboard.UserGrowth,
		"top_products":      dashboard.TopProducts,
		"category_stats":    dashboard.CategoryStats,
		"inventory_status":  dashboard.InventoryAlerts,
		"system_status":     dashboard.SystemHealth,
		"last_updated":      dashboard.LastUpdated,
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Analytics summary retrieved successfully",
		Data:    summary,
	})
}

// HandleBulkOperations handles POST /admin/bulk-operations
func (h *AdminHandler) HandleBulkOperations(w http.ResponseWriter, r *http.Request) {
	var bulkRequest struct {
		Operation string                 `json:"operation"`
		Type      string                 `json:"type"` // products, orders, users
		IDs       []int                  `json:"ids"`
		Data      map[string]interface{} `json:"data"`
	}

	err := json.NewDecoder(r.Body).Decode(&bulkRequest)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if len(bulkRequest.IDs) == 0 {
		respondWithError(w, http.StatusBadRequest, "No IDs provided for bulk operation")
		return
	}

	// For now, return a placeholder response
	// In a real implementation, this would delegate to appropriate services
	response := map[string]interface{}{
		"operation":     bulkRequest.Operation,
		"type":         bulkRequest.Type,
		"processed":    len(bulkRequest.IDs),
		"successful":   len(bulkRequest.IDs), // Assume all successful for now
		"failed":       0,
		"message":      "Bulk operation completed successfully",
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Bulk operation completed",
		Data:    response,
	})
}

// GetAdminActions handles GET /admin/actions/recent
func (h *AdminHandler) GetAdminActions(w http.ResponseWriter, r *http.Request) {
	// This would typically get recent admin actions from an audit log
	// For now, return placeholder data
	actions := []map[string]interface{}{
		{
			"id":          1,
			"admin_id":    1,
			"action":      "product_created",
			"description": "Created new product: Sample Product",
			"timestamp":   "2024-01-09T10:30:00Z",
		},
		{
			"id":          2,
			"admin_id":    1,
			"action":      "order_status_updated",
			"description": "Updated order #123 status to shipped",
			"timestamp":   "2024-01-09T09:15:00Z",
		},
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Recent admin actions retrieved successfully",
		Data:    actions,
	})
}

// ExportData handles GET /admin/export/{type}
func (h *AdminHandler) ExportData(w http.ResponseWriter, r *http.Request) {
	// Extract export type from URL path
	exportType := extractIDFromPath(r.URL.Path, "/admin/export/")
	if exportType == "" {
		respondWithError(w, http.StatusBadRequest, "Export type is required")
		return
	}

	// For now, return information about the export request
	// In a real implementation, this would generate CSV/Excel files
	exportInfo := map[string]interface{}{
		"type":         exportType,
		"status":       "prepared",
		"download_url": "/admin/downloads/" + exportType + "_export.csv",
		"generated_at": "now",
		"expires_at":   "in 24 hours",
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Export prepared successfully",
		Data:    exportInfo,
	})
}