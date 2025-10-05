package services

import (
	"fmt"
	"strings"

	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/repository"
)

type ProductService interface {
	CreateProduct(product *models.CreateProductRequest) (*models.Product, error)
	GetProductByID(id int) (*models.ProductWithCategory, error)
	GetProductBySKU(sku string) (*models.Product, error)
	GetProductBySlug(slug string) (*models.ProductWithCategory, error)
	UpdateProduct(id int, updates *models.UpdateProductRequest) (*models.Product, error)
	DeleteProduct(id int) error
	SearchProducts(params *models.ProductSearchParams) (*models.ProductListResponse, error)
	GetFeaturedProducts(limit int) ([]models.ProductWithCategory, error)
	UpdateStock(id int, quantity int) error
	GetLowStockProducts(threshold int) ([]models.Product, error)
	ValidateProduct(product *models.CreateProductRequest) error
	GenerateSlug(name string) string
}

type productService struct {
	productRepo  repository.ProductRepository
	categoryRepo repository.CategoryRepository
}

func NewProductService(productRepo repository.ProductRepository, categoryRepo repository.CategoryRepository) ProductService {
	return &productService{
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *productService) CreateProduct(product *models.CreateProductRequest) (*models.Product, error) {
	// Validate product data
	if err := s.ValidateProduct(product); err != nil {
		return nil, err
	}

	// Validate category if provided
	if product.CategoryID != nil {
		_, err := s.categoryRepo.GetCategoryByID(*product.CategoryID)
		if err != nil {
			return nil, fmt.Errorf("invalid category: %v", err)
		}
	}

	// Generate slug if not provided
	if product.Slug == nil || *product.Slug == "" {
		slug := s.GenerateSlug(product.Name)
		product.Slug = &slug
	}

	// Validate SKU uniqueness if provided
	if product.SKU != nil && *product.SKU != "" {
		existingProduct, err := s.productRepo.GetProductBySKU(*product.SKU)
		if err == nil && existingProduct != nil {
			return nil, fmt.Errorf("product with SKU '%s' already exists", *product.SKU)
		}
	}

	// Create the product
	return s.productRepo.CreateProduct(product)
}

func (s *productService) GetProductByID(id int) (*models.ProductWithCategory, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid product ID: %d", id)
	}

	return s.productRepo.GetProductByID(id)
}

func (s *productService) GetProductBySKU(sku string) (*models.Product, error) {
	if sku == "" {
		return nil, fmt.Errorf("SKU cannot be empty")
	}

	return s.productRepo.GetProductBySKU(sku)
}

func (s *productService) GetProductBySlug(slug string) (*models.ProductWithCategory, error) {
	if slug == "" {
		return nil, fmt.Errorf("slug cannot be empty")
	}

	return s.productRepo.GetProductBySlug(slug)
}

func (s *productService) UpdateProduct(id int, updates *models.UpdateProductRequest) (*models.Product, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid product ID: %d", id)
	}

	// Check if product exists
	existingProduct, err := s.productRepo.GetProductByID(id)
	if err != nil {
		return nil, fmt.Errorf("product not found: %v", err)
	}

	// Validate category if being updated
	if updates.CategoryID != nil {
		_, err := s.categoryRepo.GetCategoryByID(*updates.CategoryID)
		if err != nil {
			return nil, fmt.Errorf("invalid category: %v", err)
		}
	}

	// Validate SKU uniqueness if being updated
	if updates.SKU != nil && *updates.SKU != "" {
		if existingProduct.SKU == nil || *existingProduct.SKU != *updates.SKU {
			existingBySKU, err := s.productRepo.GetProductBySKU(*updates.SKU)
			if err == nil && existingBySKU != nil && existingBySKU.ID != id {
				return nil, fmt.Errorf("product with SKU '%s' already exists", *updates.SKU)
			}
		}
	}

	// Validate price if being updated
	if updates.Price != nil && *updates.Price < 0 {
		return nil, fmt.Errorf("price cannot be negative")
	}

	// Validate stock quantity if being updated
	if updates.StockQuantity != nil && *updates.StockQuantity < 0 {
		return nil, fmt.Errorf("stock quantity cannot be negative")
	}

	// Update the product
	return s.productRepo.UpdateProduct(id, updates)
}

func (s *productService) DeleteProduct(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid product ID: %d", id)
	}

	// Check if product exists
	_, err := s.productRepo.GetProductByID(id)
	if err != nil {
		return fmt.Errorf("product not found: %v", err)
	}

	// Perform soft delete
	return s.productRepo.DeleteProduct(id)
}

func (s *productService) SearchProducts(params *models.ProductSearchParams) (*models.ProductListResponse, error) {
	// Set default values
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 || params.Limit > 100 {
		params.Limit = 20
	}

	// Validate price range
	if params.MinPrice != nil && params.MaxPrice != nil {
		if *params.MinPrice > *params.MaxPrice {
			return nil, fmt.Errorf("minimum price cannot be greater than maximum price")
		}
	}

	// Validate price values
	if params.MinPrice != nil && *params.MinPrice < 0 {
		return nil, fmt.Errorf("minimum price cannot be negative")
	}
	if params.MaxPrice != nil && *params.MaxPrice < 0 {
		return nil, fmt.Errorf("maximum price cannot be negative")
	}

	// Validate category if provided
	if params.CategoryID != nil {
		_, err := s.categoryRepo.GetCategoryByID(*params.CategoryID)
		if err != nil {
			return nil, fmt.Errorf("invalid category: %v", err)
		}
	}

	return s.productRepo.SearchProducts(params)
}

func (s *productService) GetFeaturedProducts(limit int) ([]models.ProductWithCategory, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return s.productRepo.GetFeaturedProducts(limit)
}

func (s *productService) UpdateStock(id int, quantity int) error {
	if id <= 0 {
		return fmt.Errorf("invalid product ID: %d", id)
	}
	if quantity < 0 {
		return fmt.Errorf("stock quantity cannot be negative")
	}

	// Check if product exists
	_, err := s.productRepo.GetProductByID(id)
	if err != nil {
		return fmt.Errorf("product not found: %v", err)
	}

	return s.productRepo.UpdateStock(id, quantity)
}

func (s *productService) GetLowStockProducts(threshold int) ([]models.Product, error) {
	if threshold < 0 {
		threshold = 10 // Default threshold
	}

	return s.productRepo.GetLowStockProducts(threshold)
}

func (s *productService) ValidateProduct(product *models.CreateProductRequest) error {
	// Validate required fields
	if product.Name == "" {
		return fmt.Errorf("product name is required")
	}

	if len(product.Name) > 255 {
		return fmt.Errorf("product name cannot exceed 255 characters")
	}

	if product.Price <= 0 {
		return fmt.Errorf("product price must be greater than 0")
	}

	if product.StockQuantity < 0 {
		return fmt.Errorf("stock quantity cannot be negative")
	}

	// Validate optional fields
	if product.Description != nil && len(*product.Description) > 5000 {
		return fmt.Errorf("product description cannot exceed 5000 characters")
	}

	if product.SKU != nil && *product.SKU != "" && len(*product.SKU) > 100 {
		return fmt.Errorf("SKU cannot exceed 100 characters")
	}

	if product.Brand != nil && *product.Brand != "" && len(*product.Brand) > 100 {
		return fmt.Errorf("brand cannot exceed 100 characters")
	}

	if product.Weight != nil && *product.Weight < 0 {
		return fmt.Errorf("weight cannot be negative")
	}

	if product.MetaTitle != nil && len(*product.MetaTitle) > 255 {
		return fmt.Errorf("meta title cannot exceed 255 characters")
	}

	if product.MetaDescription != nil && len(*product.MetaDescription) > 1000 {
		return fmt.Errorf("meta description cannot exceed 1000 characters")
	}

	if product.Slug != nil && *product.Slug != "" {
		if len(*product.Slug) > 255 {
			return fmt.Errorf("slug cannot exceed 255 characters")
		}
		// Basic slug validation - should contain only lowercase letters, numbers, and hyphens
		if !isValidSlug(*product.Slug) {
			return fmt.Errorf("slug can only contain lowercase letters, numbers, and hyphens")
		}
	}

	return nil
}

func (s *productService) GenerateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)
	
	// Replace spaces and special characters with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")
	
	// Remove multiple consecutive hyphens
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	
	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")
	
	// Keep only alphanumeric characters and hyphens
	var result strings.Builder
	for _, char := range slug {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' {
			result.WriteRune(char)
		}
	}
	
	return result.String()
}

// isValidSlug checks if a slug contains only valid characters
func isValidSlug(slug string) bool {
	for _, char := range slug {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-') {
			return false
		}
	}
	return true
}