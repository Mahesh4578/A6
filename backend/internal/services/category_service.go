package services

import (
	"fmt"
	"strings"

	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/repository"
)

type CategoryService interface {
	CreateCategory(category *models.CreateCategoryRequest) (*models.Category, error)
	GetCategoryByID(id int) (*models.Category, error)
	GetCategoryByName(name string) (*models.Category, error)
	UpdateCategory(id int, updates *models.UpdateCategoryRequest) (*models.Category, error)
	DeleteCategory(id int) error
	GetAllCategories() ([]models.Category, error)
	GetCategoriesWithProductCount() ([]map[string]interface{}, error)
	SearchCategories(query string) ([]models.Category, error)
	ValidateCategory(category *models.CreateCategoryRequest) error
}

type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) CategoryService {
	return &categoryService{
		categoryRepo: categoryRepo,
	}
}

func (s *categoryService) CreateCategory(category *models.CreateCategoryRequest) (*models.Category, error) {
	// Validate category data
	if err := s.ValidateCategory(category); err != nil {
		return nil, err
	}

	// Check if category with same name already exists
	existingCategory, err := s.categoryRepo.GetCategoryByName(category.Name)
	if err == nil && existingCategory != nil {
		return nil, fmt.Errorf("category with name '%s' already exists", category.Name)
	}

	// Create the category
	return s.categoryRepo.CreateCategory(category)
}

func (s *categoryService) GetCategoryByID(id int) (*models.Category, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid category ID: %d", id)
	}

	return s.categoryRepo.GetCategoryByID(id)
}

func (s *categoryService) GetCategoryByName(name string) (*models.Category, error) {
	if name == "" {
		return nil, fmt.Errorf("category name cannot be empty")
	}

	return s.categoryRepo.GetCategoryByName(name)
}

func (s *categoryService) UpdateCategory(id int, updates *models.UpdateCategoryRequest) (*models.Category, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid category ID: %d", id)
	}

	// Validate update data
	if err := s.validateCategoryUpdate(updates); err != nil {
		return nil, err
	}

	// Check if category exists
	existingCategory, err := s.categoryRepo.GetCategoryByID(id)
	if err != nil {
		return nil, fmt.Errorf("category not found: %v", err)
	}

	// Check if new name conflicts with existing categories
	if existingCategory.Name != updates.Name {
		conflictCategory, err := s.categoryRepo.GetCategoryByName(updates.Name)
		if err == nil && conflictCategory != nil && conflictCategory.ID != id {
			return nil, fmt.Errorf("category with name '%s' already exists", updates.Name)
		}
	}

	// Update the category
	return s.categoryRepo.UpdateCategory(id, updates)
}

func (s *categoryService) DeleteCategory(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid category ID: %d", id)
	}

	// Check if category exists
	_, err := s.categoryRepo.GetCategoryByID(id)
	if err != nil {
		return fmt.Errorf("category not found: %v", err)
	}

	// The repository will handle checking for associated products
	// and will return an error if products exist
	return s.categoryRepo.DeleteCategory(id)
}

func (s *categoryService) GetAllCategories() ([]models.Category, error) {
	return s.categoryRepo.GetAllCategories()
}

func (s *categoryService) GetCategoriesWithProductCount() ([]map[string]interface{}, error) {
	return s.categoryRepo.GetCategoriesWithProductCount()
}

func (s *categoryService) SearchCategories(query string) ([]models.Category, error) {
	// Get all categories
	allCategories, err := s.categoryRepo.GetAllCategories()
	if err != nil {
		return nil, err
	}

	// If no query provided, return all categories
	if query == "" {
		return allCategories, nil
	}

	// Filter categories by name containing the query (case-insensitive)
	var filteredCategories []models.Category
	query = strings.ToLower(query)
	
	for _, category := range allCategories {
		if strings.Contains(strings.ToLower(category.Name), query) {
			filteredCategories = append(filteredCategories, category)
		}
	}

	return filteredCategories, nil
}

func (s *categoryService) ValidateCategory(category *models.CreateCategoryRequest) error {
	// Validate required fields
	if category.Name == "" {
		return fmt.Errorf("category name is required")
	}

	// Trim whitespace
	category.Name = strings.TrimSpace(category.Name)

	// Check length
	if len(category.Name) > 255 {
		return fmt.Errorf("category name cannot exceed 255 characters")
	}

	if len(category.Name) < 2 {
		return fmt.Errorf("category name must be at least 2 characters long")
	}

	// Check for valid characters (allow letters, numbers, spaces, hyphens, and underscores)
	if !isValidCategoryName(category.Name) {
		return fmt.Errorf("category name contains invalid characters")
	}

	return nil
}

func (s *categoryService) validateCategoryUpdate(updates *models.UpdateCategoryRequest) error {
	// Validate required fields
	if updates.Name == "" {
		return fmt.Errorf("category name is required")
	}

	// Trim whitespace
	updates.Name = strings.TrimSpace(updates.Name)

	// Check length
	if len(updates.Name) > 255 {
		return fmt.Errorf("category name cannot exceed 255 characters")
	}

	if len(updates.Name) < 2 {
		return fmt.Errorf("category name must be at least 2 characters long")
	}

	// Check for valid characters
	if !isValidCategoryName(updates.Name) {
		return fmt.Errorf("category name contains invalid characters")
	}

	return nil
}

// isValidCategoryName checks if a category name contains only valid characters
func isValidCategoryName(name string) bool {
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') || 
			(char >= 'A' && char <= 'Z') || 
			(char >= '0' && char <= '9') || 
			char == ' ' || char == '-' || char == '_' || char == '&') {
			return false
		}
	}
	return true
}

// Additional utility methods for category management

// GetCategoryStats returns statistics about categories
func (s *categoryService) GetCategoryStats() (map[string]interface{}, error) {
	categories, err := s.GetAllCategories()
	if err != nil {
		return nil, err
	}

	categoriesWithCount, err := s.GetCategoriesWithProductCount()
	if err != nil {
		return nil, err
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

	return map[string]interface{}{
		"total_categories":           totalCategories,
		"categories_with_products":   categoriesWithProducts,
		"categories_without_products": totalCategories - categoriesWithProducts,
		"total_products":             totalProducts,
		"average_products_per_category": func() float64 {
			if categoriesWithProducts == 0 {
				return 0
			}
			return float64(totalProducts) / float64(categoriesWithProducts)
		}(),
	}, nil
}
