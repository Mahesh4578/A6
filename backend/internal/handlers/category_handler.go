package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/services"
)

type CategoryHandler struct {
	categoryService services.CategoryService
}

func NewCategoryHandler(categoryService services.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

// CreateCategory handles POST /categories
func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.CreateCategoryRequest
	err := json.NewDecoder(r.Body).Decode(&category)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	createdCategory, err := h.categoryService.CreateCategory(&category)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Category created successfully",
		Data:    createdCategory,
	})
}

// GetCategory handles GET /categories/{id}
func (h *CategoryHandler) GetCategory(w http.ResponseWriter, r *http.Request) {
	idStr := extractIDFromPath(r.URL.Path, "/categories/")
	if idStr == "" {
		respondWithError(w, http.StatusBadRequest, "Category ID is required")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	category, err := h.categoryService.GetCategoryByID(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Category not found")
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    category,
	})
}

// GetAllCategories handles GET /categories
func (h *CategoryHandler) GetAllCategories(w http.ResponseWriter, r *http.Request) {
	// Check if request wants categories with product count
	includeCount := r.URL.Query().Get("include_count")
	
	if includeCount == "true" {
		categories, err := h.categoryService.GetCategoriesWithProductCount()
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		respondWithJSON(w, http.StatusOK, models.APIResponse{
			Success: true,
			Data:    categories,
		})
		return
	}

	categories, err := h.categoryService.GetAllCategories()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    categories,
	})
}

// UpdateCategory handles PUT /categories/{id}
func (h *CategoryHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	idStr := extractIDFromPath(r.URL.Path, "/categories/")
	if idStr == "" {
		respondWithError(w, http.StatusBadRequest, "Category ID is required")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var updates models.UpdateCategoryRequest
	err = json.NewDecoder(r.Body).Decode(&updates)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	updatedCategory, err := h.categoryService.UpdateCategory(id, &updates)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Category updated successfully",
		Data:    updatedCategory,
	})
}

// DeleteCategory handles DELETE /categories/{id}
func (h *CategoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	idStr := extractIDFromPath(r.URL.Path, "/categories/")
	if idStr == "" {
		respondWithError(w, http.StatusBadRequest, "Category ID is required")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	err = h.categoryService.DeleteCategory(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else if strings.Contains(err.Error(), "cannot delete category with") {
			respondWithError(w, http.StatusConflict, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Category deleted successfully",
	})
}

// SearchCategories handles GET /categories/search
func (h *CategoryHandler) SearchCategories(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	
	categories, err := h.categoryService.SearchCategories(query)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    categories,
	})
}

// GetCategoryStats handles GET /categories/stats
func (h *CategoryHandler) GetCategoryStats(w http.ResponseWriter, r *http.Request) {
	// Note: This method is not part of the interface, but it's useful for admin purposes
	// We'll need to add it to the service interface or create a separate method
	
	// For now, let's return basic category count
	categories, err := h.categoryService.GetAllCategories()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	categoriesWithCount, err := h.categoryService.GetCategoriesWithProductCount()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	totalCategories := len(categories)
	categoriesWithProducts := 0
	totalProducts := 0

	for _, cat := range categoriesWithCount {
		if activeCount, ok := cat["active_product_count"].(int); ok && activeCount > 0 {
			categoriesWithProducts++
			totalProducts += activeCount
		}
	}

	stats := map[string]interface{}{
		"total_categories":             totalCategories,
		"categories_with_products":     categoriesWithProducts,
		"categories_without_products":  totalCategories - categoriesWithProducts,
		"total_products":               totalProducts,
		"average_products_per_category": func() float64 {
			if categoriesWithProducts == 0 {
				return 0
			}
			return float64(totalProducts) / float64(categoriesWithProducts)
		}(),
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// GetCategoryByName handles GET /categories/name/{name}
func (h *CategoryHandler) GetCategoryByName(w http.ResponseWriter, r *http.Request) {
	name := extractNameFromPath(r.URL.Path, "/categories/name/")
	if name == "" {
		respondWithError(w, http.StatusBadRequest, "Category name is required")
		return
	}

	category, err := h.categoryService.GetCategoryByName(name)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Category not found")
		return
	}

	respondWithJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    category,
	})
}

// Helper functions specific to category handler

func extractNameFromPath(path, prefix string) string {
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

// validateCategoryRequest validates incoming category request
func validateCategoryRequest(category *models.CreateCategoryRequest) error {
	if category.Name == "" {
		return &ValidationError{"Category name is required"}
	}
	if len(category.Name) > 255 {
		return &ValidationError{"Category name cannot exceed 255 characters"}
	}
	return nil
}

// ValidationError represents a validation error
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Additional utility functions for category operations

// handleCategoryBulkOperations handles bulk operations on categories
func (h *CategoryHandler) HandleCategoryBulkOperations(w http.ResponseWriter, r *http.Request) {
	var bulkRequest struct {
		Operation  string `json:"operation"` // "delete", "activate", "deactivate"
		CategoryIDs []int  `json:"category_ids"`
	}
	
	err := json.NewDecoder(r.Body).Decode(&bulkRequest)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if len(bulkRequest.CategoryIDs) == 0 {
		respondWithError(w, http.StatusBadRequest, "No category IDs provided")
		return
	}

	var results []map[string]interface{}
	var errors []string

	for _, categoryID := range bulkRequest.CategoryIDs {
		switch bulkRequest.Operation {
		case "delete":
			err := h.categoryService.DeleteCategory(categoryID)
			if err != nil {
				errors = append(errors, err.Error())
			} else {
				results = append(results, map[string]interface{}{
					"id":     categoryID,
					"status": "deleted",
				})
			}
		default:
			respondWithError(w, http.StatusBadRequest, "Invalid operation")
			return
		}
	}

	response := map[string]interface{}{
		"results": results,
		"errors":  errors,
	}

	if len(errors) > 0 {
		respondWithJSON(w, http.StatusPartialContent, models.APIResponse{
			Success: false,
			Message: "Some operations failed",
			Data:    response,
		})
	} else {
		respondWithJSON(w, http.StatusOK, models.APIResponse{
			Success: true,
			Message: "All operations completed successfully",
			Data:    response,
		})
	}
}