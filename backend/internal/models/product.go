package models

import (
	"time"
	"encoding/json"
)

// Product represents a product in the e-commerce system
type Product struct {
	ID              int             `json:"id" db:"id"`
	Name            string          `json:"name" db:"name"`
	Description     *string         `json:"description" db:"description"`
	Price           float64         `json:"price" db:"price"`
	CategoryID      *int            `json:"category_id" db:"category_id"`
	SKU             *string         `json:"sku" db:"sku"`
	Brand           *string         `json:"brand" db:"brand"`
	StockQuantity   int             `json:"stock_quantity" db:"stock_quantity"`
	Images          json.RawMessage `json:"images" db:"images"`
	Sizes           json.RawMessage `json:"sizes" db:"sizes"`
	Colors          json.RawMessage `json:"colors" db:"colors"`
	Weight          *float64        `json:"weight" db:"weight"`
	Dimensions      json.RawMessage `json:"dimensions" db:"dimensions"`
	IsFeatured      bool            `json:"is_featured" db:"is_featured"`
	IsActive        bool            `json:"is_active" db:"is_active"`
	MetaTitle       *string         `json:"meta_title" db:"meta_title"`
	MetaDescription *string         `json:"meta_description" db:"meta_description"`
	Slug            *string         `json:"slug" db:"slug"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at" db:"updated_at"`
}

// Category represents a product category
type Category struct {
	ID   int    `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

// ProductWithCategory represents a product with its category information
type ProductWithCategory struct {
	Product
	Category *Category `json:"category,omitempty"`
}

// CreateProductRequest represents the request payload for product creation
type CreateProductRequest struct {
	Name            string          `json:"name" validate:"required"`
	Description     *string         `json:"description"`
	Price           float64         `json:"price" validate:"required,gt=0"`
	CategoryID      *int            `json:"category_id"`
	SKU             *string         `json:"sku"`
	Brand           *string         `json:"brand"`
	StockQuantity   int             `json:"stock_quantity" validate:"gte=0"`
	Images          json.RawMessage `json:"images"`
	Sizes           json.RawMessage `json:"sizes"`
	Colors          json.RawMessage `json:"colors"`
	Weight          *float64        `json:"weight"`
	Dimensions      json.RawMessage `json:"dimensions"`
	IsFeatured      bool            `json:"is_featured"`
	IsActive        bool            `json:"is_active"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	Slug            *string         `json:"slug"`
}

// UpdateProductRequest represents the request payload for product updates
type UpdateProductRequest struct {
	Name            *string         `json:"name"`
	Description     *string         `json:"description"`
	Price           *float64        `json:"price" validate:"omitempty,gt=0"`
	CategoryID      *int            `json:"category_id"`
	SKU             *string         `json:"sku"`
	Brand           *string         `json:"brand"`
	StockQuantity   *int            `json:"stock_quantity" validate:"omitempty,gte=0"`
	Images          json.RawMessage `json:"images"`
	Sizes           json.RawMessage `json:"sizes"`
	Colors          json.RawMessage `json:"colors"`
	Weight          *float64        `json:"weight"`
	Dimensions      json.RawMessage `json:"dimensions"`
	IsFeatured      *bool           `json:"is_featured"`
	IsActive        *bool           `json:"is_active"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	Slug            *string         `json:"slug"`
}

// ProductSearchParams represents search and filter parameters for products
type ProductSearchParams struct {
	Query      string   `json:"query"`
	CategoryID *int     `json:"category_id"`
	Brand      string   `json:"brand"`
	MinPrice   *float64 `json:"min_price"`
	MaxPrice   *float64 `json:"max_price"`
	Size       string   `json:"size"`
	Color      string   `json:"color"`
	IsFeatured *bool    `json:"is_featured"`
	IsActive   *bool    `json:"is_active"`
	SortBy     string   `json:"sort_by"` // name, price, created_at
	SortOrder  string   `json:"sort_order"` // asc, desc
	Page       int      `json:"page"`
	Limit      int      `json:"limit"`
}

// ProductListResponse represents the response for product list
type ProductListResponse struct {
	Products []ProductWithCategory `json:"products"`
	Total    int                   `json:"total"`
	Page     int                   `json:"page"`
	Limit    int                   `json:"limit"`
	HasNext  bool                  `json:"has_next"`
	HasPrev  bool                  `json:"has_prev"`
}

// CreateCategoryRequest represents the request payload for category creation
type CreateCategoryRequest struct {
	Name string `json:"name" validate:"required"`
}

// UpdateCategoryRequest represents the request payload for category updates
type UpdateCategoryRequest struct {
	Name string `json:"name" validate:"required"`
}

// ProductImage represents a product image
type ProductImage struct {
	URL       string `json:"url"`
	Alt       string `json:"alt"`
	IsPrimary bool   `json:"is_primary"`
}

// ProductDimensions represents product dimensions
type ProductDimensions struct {
	Length float64 `json:"length"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Unit   string  `json:"unit"` // cm, inches, etc.
}