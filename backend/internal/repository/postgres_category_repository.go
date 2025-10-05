package repository

import (
	"database/sql"
	"fmt"

	"github.com/leelamahesh/A6/backend/internal/models"
)

type PostgresCategoryRepository struct {
	DB *sql.DB
}

func NewPostgresCategoryRepository(db *sql.DB) CategoryRepository {
	return &PostgresCategoryRepository{DB: db}
}

func (r *PostgresCategoryRepository) CreateCategory(category *models.CreateCategoryRequest) (*models.Category, error) {
	query := `INSERT INTO categories (name) VALUES ($1) RETURNING id, name`
	
	var c models.Category
	err := r.DB.QueryRow(query, category.Name).Scan(&c.ID, &c.Name)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *PostgresCategoryRepository) GetCategoryByID(id int) (*models.Category, error) {
	query := `SELECT id, name FROM categories WHERE id = $1`
	
	var c models.Category
	err := r.DB.QueryRow(query, id).Scan(&c.ID, &c.Name)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *PostgresCategoryRepository) GetCategoryByName(name string) (*models.Category, error) {
	query := `SELECT id, name FROM categories WHERE name = $1`
	
	var c models.Category
	err := r.DB.QueryRow(query, name).Scan(&c.ID, &c.Name)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *PostgresCategoryRepository) UpdateCategory(id int, updates *models.UpdateCategoryRequest) (*models.Category, error) {
	query := `UPDATE categories SET name = $1 WHERE id = $2 RETURNING id, name`
	
	var c models.Category
	err := r.DB.QueryRow(query, updates.Name, id).Scan(&c.ID, &c.Name)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *PostgresCategoryRepository) DeleteCategory(id int) error {
	// Check if category has associated products
	var productCount int
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM products WHERE category_id = $1 AND is_active = true`, id).Scan(&productCount)
	if err != nil {
		return err
	}

	if productCount > 0 {
		return fmt.Errorf("cannot delete category with %d associated products", productCount)
	}

	// Delete the category
	query := `DELETE FROM categories WHERE id = $1`
	result, err := r.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("category with id %d not found", id)
	}

	return nil
}

func (r *PostgresCategoryRepository) GetAllCategories() ([]models.Category, error) {
	query := `SELECT id, name FROM categories ORDER BY name ASC`
	
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		err := rows.Scan(&c.ID, &c.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	return categories, nil
}

func (r *PostgresCategoryRepository) GetCategoriesWithProductCount() ([]map[string]interface{}, error) {
	query := `
		SELECT 
			c.id, 
			c.name, 
			COUNT(p.id) as product_count,
			COUNT(CASE WHEN p.is_active = true THEN 1 END) as active_product_count
		FROM categories c 
		LEFT JOIN products p ON c.id = p.category_id 
		GROUP BY c.id, c.name 
		ORDER BY c.name ASC`
	
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []map[string]interface{}
	for rows.Next() {
		var id int
		var name string
		var productCount int
		var activeProductCount int

		err := rows.Scan(&id, &name, &productCount, &activeProductCount)
		if err != nil {
			return nil, err
		}

		category := map[string]interface{}{
			"id":                   id,
			"name":                 name,
			"product_count":        productCount,
			"active_product_count": activeProductCount,
		}
		categories = append(categories, category)
	}

	return categories, nil
}