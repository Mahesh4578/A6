package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/leelamahesh/A6/backend/internal/models"
)

type PostgresProductRepository struct {
	DB *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) ProductRepository {
	return &PostgresProductRepository{DB: db}
}

func (r *PostgresProductRepository) CreateProduct(product *models.CreateProductRequest) (*models.Product, error) {
	query := `
		INSERT INTO products (
			name, description, price, category_id, sku, brand, stock_quantity,
			images, sizes, colors, weight, dimensions, is_featured, is_active,
			meta_title, meta_description, slug, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
		) RETURNING id, created_at, updated_at`

	var p models.Product
	now := time.Now()
	
	// Handle JSON fields - provide defaults if nil
	images := product.Images
	if images == nil {
		images = []byte("[]")
	}
	
	sizes := product.Sizes
	if sizes == nil {
		sizes = []byte("[]")
	}
	
	colors := product.Colors
	if colors == nil {
		colors = []byte("[]")
	}
	
	dimensions := product.Dimensions
	if dimensions == nil {
		dimensions = []byte("{}")
	}
	
	err := r.DB.QueryRow(
		query,
		product.Name,
		product.Description,
		product.Price,
		product.CategoryID,
		product.SKU,
		product.Brand,
		product.StockQuantity,
		images,
		sizes,
		colors,
		product.Weight,
		dimensions,
		product.IsFeatured,
		product.IsActive,
		product.MetaTitle,
		product.MetaDescription,
		product.Slug,
		now,
		now,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return nil, err
	}

	// Fill in the rest of the fields
	p.Name = product.Name
	p.Description = product.Description
	p.Price = product.Price
	p.CategoryID = product.CategoryID
	p.SKU = product.SKU
	p.Brand = product.Brand
	p.StockQuantity = product.StockQuantity
	p.Images = product.Images
	p.Sizes = product.Sizes
	p.Colors = product.Colors
	p.Weight = product.Weight
	p.Dimensions = product.Dimensions
	p.IsFeatured = product.IsFeatured
	p.IsActive = product.IsActive
	p.MetaTitle = product.MetaTitle
	p.MetaDescription = product.MetaDescription
	p.Slug = product.Slug

	return &p, nil
}

func (r *PostgresProductRepository) GetProductByID(id int) (*models.ProductWithCategory, error) {
	query := `
		SELECT 
			p.id, p.name, p.description, p.price, p.category_id, p.sku, p.brand,
			p.stock_quantity, p.images, p.sizes, p.colors, p.weight, p.dimensions,
			p.is_featured, p.is_active, p.meta_title, p.meta_description, p.slug,
			p.created_at, p.updated_at,
			c.id as cat_id, c.name as cat_name
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.id = $1 AND p.is_active = true`

	var pwc models.ProductWithCategory
	var catID sql.NullInt64
	var catName sql.NullString

	err := r.DB.QueryRow(query, id).Scan(
		&pwc.ID, &pwc.Name, &pwc.Description, &pwc.Price, &pwc.CategoryID,
		&pwc.SKU, &pwc.Brand, &pwc.StockQuantity, &pwc.Images, &pwc.Sizes,
		&pwc.Colors, &pwc.Weight, &pwc.Dimensions, &pwc.IsFeatured, &pwc.IsActive,
		&pwc.MetaTitle, &pwc.MetaDescription, &pwc.Slug, &pwc.CreatedAt, &pwc.UpdatedAt,
		&catID, &catName,
	)

	if err != nil {
		return nil, err
	}

	// Set category if it exists
	if catID.Valid && catName.Valid {
		pwc.Category = &models.Category{
			ID:   int(catID.Int64),
			Name: catName.String,
		}
	}

	return &pwc, nil
}

func (r *PostgresProductRepository) GetProductBySKU(sku string) (*models.Product, error) {
	query := `
		SELECT 
			id, name, description, price, category_id, sku, brand, stock_quantity,
			images, sizes, colors, weight, dimensions, is_featured, is_active,
			meta_title, meta_description, slug, created_at, updated_at
		FROM products 
		WHERE sku = $1 AND is_active = true`

	var p models.Product
	err := r.DB.QueryRow(query, sku).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.CategoryID, &p.SKU,
		&p.Brand, &p.StockQuantity, &p.Images, &p.Sizes, &p.Colors,
		&p.Weight, &p.Dimensions, &p.IsFeatured, &p.IsActive,
		&p.MetaTitle, &p.MetaDescription, &p.Slug, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *PostgresProductRepository) GetProductBySlug(slug string) (*models.ProductWithCategory, error) {
	query := `
		SELECT 
			p.id, p.name, p.description, p.price, p.category_id, p.sku, p.brand,
			p.stock_quantity, p.images, p.sizes, p.colors, p.weight, p.dimensions,
			p.is_featured, p.is_active, p.meta_title, p.meta_description, p.slug,
			p.created_at, p.updated_at,
			c.id as cat_id, c.name as cat_name
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.slug = $1 AND p.is_active = true`

	var pwc models.ProductWithCategory
	var catID sql.NullInt64
	var catName sql.NullString

	err := r.DB.QueryRow(query, slug).Scan(
		&pwc.ID, &pwc.Name, &pwc.Description, &pwc.Price, &pwc.CategoryID,
		&pwc.SKU, &pwc.Brand, &pwc.StockQuantity, &pwc.Images, &pwc.Sizes,
		&pwc.Colors, &pwc.Weight, &pwc.Dimensions, &pwc.IsFeatured, &pwc.IsActive,
		&pwc.MetaTitle, &pwc.MetaDescription, &pwc.Slug, &pwc.CreatedAt, &pwc.UpdatedAt,
		&catID, &catName,
	)

	if err != nil {
		return nil, err
	}

	// Set category if it exists
	if catID.Valid && catName.Valid {
		pwc.Category = &models.Category{
			ID:   int(catID.Int64),
			Name: catName.String,
		}
	}

	return &pwc, nil
}

func (r *PostgresProductRepository) UpdateProduct(id int, updates *models.UpdateProductRequest) (*models.Product, error) {
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if updates.Name != nil {
		setParts = append(setParts, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *updates.Name)
		argIndex++
	}
	if updates.Description != nil {
		setParts = append(setParts, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *updates.Description)
		argIndex++
	}
	if updates.Price != nil {
		setParts = append(setParts, fmt.Sprintf("price = $%d", argIndex))
		args = append(args, *updates.Price)
		argIndex++
	}
	if updates.CategoryID != nil {
		setParts = append(setParts, fmt.Sprintf("category_id = $%d", argIndex))
		args = append(args, *updates.CategoryID)
		argIndex++
	}
	if updates.SKU != nil {
		setParts = append(setParts, fmt.Sprintf("sku = $%d", argIndex))
		args = append(args, *updates.SKU)
		argIndex++
	}
	if updates.Brand != nil {
		setParts = append(setParts, fmt.Sprintf("brand = $%d", argIndex))
		args = append(args, *updates.Brand)
		argIndex++
	}
	if updates.StockQuantity != nil {
		setParts = append(setParts, fmt.Sprintf("stock_quantity = $%d", argIndex))
		args = append(args, *updates.StockQuantity)
		argIndex++
	}
	if updates.Images != nil {
		setParts = append(setParts, fmt.Sprintf("images = $%d", argIndex))
		args = append(args, updates.Images)
		argIndex++
	}
	if updates.Sizes != nil {
		setParts = append(setParts, fmt.Sprintf("sizes = $%d", argIndex))
		args = append(args, updates.Sizes)
		argIndex++
	}
	if updates.Colors != nil {
		setParts = append(setParts, fmt.Sprintf("colors = $%d", argIndex))
		args = append(args, updates.Colors)
		argIndex++
	}
	if updates.Weight != nil {
		setParts = append(setParts, fmt.Sprintf("weight = $%d", argIndex))
		args = append(args, *updates.Weight)
		argIndex++
	}
	if updates.Dimensions != nil {
		setParts = append(setParts, fmt.Sprintf("dimensions = $%d", argIndex))
		args = append(args, updates.Dimensions)
		argIndex++
	}
	if updates.IsFeatured != nil {
		setParts = append(setParts, fmt.Sprintf("is_featured = $%d", argIndex))
		args = append(args, *updates.IsFeatured)
		argIndex++
	}
	if updates.IsActive != nil {
		setParts = append(setParts, fmt.Sprintf("is_active = $%d", argIndex))
		args = append(args, *updates.IsActive)
		argIndex++
	}
	if updates.MetaTitle != nil {
		setParts = append(setParts, fmt.Sprintf("meta_title = $%d", argIndex))
		args = append(args, *updates.MetaTitle)
		argIndex++
	}
	if updates.MetaDescription != nil {
		setParts = append(setParts, fmt.Sprintf("meta_description = $%d", argIndex))
		args = append(args, *updates.MetaDescription)
		argIndex++
	}
	if updates.Slug != nil {
		setParts = append(setParts, fmt.Sprintf("slug = $%d", argIndex))
		args = append(args, *updates.Slug)
		argIndex++
	}

	if len(setParts) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	// Always update the updated_at timestamp
	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	// Add the ID parameter
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE products 
		SET %s 
		WHERE id = $%d
		RETURNING id, name, description, price, category_id, sku, brand, stock_quantity,
				  images, sizes, colors, weight, dimensions, is_featured, is_active,
				  meta_title, meta_description, slug, created_at, updated_at`,
		strings.Join(setParts, ", "), argIndex)

	var p models.Product
	err := r.DB.QueryRow(query, args...).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.CategoryID, &p.SKU,
		&p.Brand, &p.StockQuantity, &p.Images, &p.Sizes, &p.Colors,
		&p.Weight, &p.Dimensions, &p.IsFeatured, &p.IsActive,
		&p.MetaTitle, &p.MetaDescription, &p.Slug, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *PostgresProductRepository) DeleteProduct(id int) error {
	// Soft delete by setting is_active to false
	query := `UPDATE products SET is_active = false, updated_at = $1 WHERE id = $2`
	_, err := r.DB.Exec(query, time.Now(), id)
	return err
}

func (r *PostgresProductRepository) SearchProducts(params *models.ProductSearchParams) (*models.ProductListResponse, error) {
	// Build the WHERE clause
	whereParts := []string{"p.is_active = true"}
	args := []interface{}{}
	argIndex := 1

	if params.Query != "" {
		whereParts = append(whereParts, fmt.Sprintf("(p.name ILIKE $%d OR p.description ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+params.Query+"%")
		argIndex++
	}

	if params.CategoryID != nil {
		whereParts = append(whereParts, fmt.Sprintf("p.category_id = $%d", argIndex))
		args = append(args, *params.CategoryID)
		argIndex++
	}

	if params.Brand != "" {
		whereParts = append(whereParts, fmt.Sprintf("p.brand ILIKE $%d", argIndex))
		args = append(args, "%"+params.Brand+"%")
		argIndex++
	}

	if params.MinPrice != nil {
		whereParts = append(whereParts, fmt.Sprintf("p.price >= $%d", argIndex))
		args = append(args, *params.MinPrice)
		argIndex++
	}

	if params.MaxPrice != nil {
		whereParts = append(whereParts, fmt.Sprintf("p.price <= $%d", argIndex))
		args = append(args, *params.MaxPrice)
		argIndex++
	}

	if params.IsFeatured != nil {
		whereParts = append(whereParts, fmt.Sprintf("p.is_featured = $%d", argIndex))
		args = append(args, *params.IsFeatured)
		argIndex++
	}

	// Build ORDER BY clause
	orderBy := "p.created_at DESC"
	if params.SortBy != "" {
		sortOrder := "ASC"
		if params.SortOrder == "desc" {
			sortOrder = "DESC"
		}
		
		switch params.SortBy {
		case "name":
			orderBy = "p.name " + sortOrder
		case "price":
			orderBy = "p.price " + sortOrder
		case "created_at":
			orderBy = "p.created_at " + sortOrder
		}
	}

	// Calculate offset and limit
	page := params.Page
	if page < 1 {
		page = 1
	}
	limit := params.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Build the main query
	whereClause := strings.Join(whereParts, " AND ")
	query := fmt.Sprintf(`
		SELECT 
			p.id, p.name, p.description, p.price, p.category_id, p.sku, p.brand,
			p.stock_quantity, p.images, p.sizes, p.colors, p.weight, p.dimensions,
			p.is_featured, p.is_active, p.meta_title, p.meta_description, p.slug,
			p.created_at, p.updated_at,
			c.id as cat_id, c.name as cat_name
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d`,
		whereClause, orderBy, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.ProductWithCategory
	for rows.Next() {
		var pwc models.ProductWithCategory
		var catID sql.NullInt64
		var catName sql.NullString

		err := rows.Scan(
			&pwc.ID, &pwc.Name, &pwc.Description, &pwc.Price, &pwc.CategoryID,
			&pwc.SKU, &pwc.Brand, &pwc.StockQuantity, &pwc.Images, &pwc.Sizes,
			&pwc.Colors, &pwc.Weight, &pwc.Dimensions, &pwc.IsFeatured, &pwc.IsActive,
			&pwc.MetaTitle, &pwc.MetaDescription, &pwc.Slug, &pwc.CreatedAt, &pwc.UpdatedAt,
			&catID, &catName,
		)
		if err != nil {
			return nil, err
		}

		// Set category if it exists
		if catID.Valid && catName.Valid {
			pwc.Category = &models.Category{
				ID:   int(catID.Int64),
				Name: catName.String,
			}
		}

		products = append(products, pwc)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products p WHERE %s", whereClause)
	var total int
	err = r.DB.QueryRow(countQuery, args[:len(args)-2]...).Scan(&total)
	if err != nil {
		return nil, err
	}

	// Calculate pagination info
	hasNext := (page * limit) < total
	hasPrev := page > 1

	return &models.ProductListResponse{
		Products: products,
		Total:    total,
		Page:     page,
		Limit:    limit,
		HasNext:  hasNext,
		HasPrev:  hasPrev,
	}, nil
}

func (r *PostgresProductRepository) GetFeaturedProducts(limit int) ([]models.ProductWithCategory, error) {
	if limit <= 0 {
		limit = 10
	}

	query := `
		SELECT 
			p.id, p.name, p.description, p.price, p.category_id, p.sku, p.brand,
			p.stock_quantity, p.images, p.sizes, p.colors, p.weight, p.dimensions,
			p.is_featured, p.is_active, p.meta_title, p.meta_description, p.slug,
			p.created_at, p.updated_at,
			c.id as cat_id, c.name as cat_name
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.is_featured = true AND p.is_active = true
		ORDER BY p.created_at DESC
		LIMIT $1`

	rows, err := r.DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.ProductWithCategory
	for rows.Next() {
		var pwc models.ProductWithCategory
		var catID sql.NullInt64
		var catName sql.NullString

		err := rows.Scan(
			&pwc.ID, &pwc.Name, &pwc.Description, &pwc.Price, &pwc.CategoryID,
			&pwc.SKU, &pwc.Brand, &pwc.StockQuantity, &pwc.Images, &pwc.Sizes,
			&pwc.Colors, &pwc.Weight, &pwc.Dimensions, &pwc.IsFeatured, &pwc.IsActive,
			&pwc.MetaTitle, &pwc.MetaDescription, &pwc.Slug, &pwc.CreatedAt, &pwc.UpdatedAt,
			&catID, &catName,
		)
		if err != nil {
			return nil, err
		}

		// Set category if it exists
		if catID.Valid && catName.Valid {
			pwc.Category = &models.Category{
				ID:   int(catID.Int64),
				Name: catName.String,
			}
		}

		products = append(products, pwc)
	}

	return products, nil
}

func (r *PostgresProductRepository) UpdateStock(id int, quantity int) error {
	query := `UPDATE products SET stock_quantity = $1, updated_at = $2 WHERE id = $3`
	_, err := r.DB.Exec(query, quantity, time.Now(), id)
	return err
}

func (r *PostgresProductRepository) GetLowStockProducts(threshold int) ([]models.Product, error) {
	query := `
		SELECT 
			id, name, description, price, category_id, sku, brand, stock_quantity,
			images, sizes, colors, weight, dimensions, is_featured, is_active,
			meta_title, meta_description, slug, created_at, updated_at
		FROM products 
		WHERE stock_quantity <= $1 AND is_active = true
		ORDER BY stock_quantity ASC`

	rows, err := r.DB.Query(query, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.CategoryID, &p.SKU,
			&p.Brand, &p.StockQuantity, &p.Images, &p.Sizes, &p.Colors,
			&p.Weight, &p.Dimensions, &p.IsFeatured, &p.IsActive,
			&p.MetaTitle, &p.MetaDescription, &p.Slug, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil
}