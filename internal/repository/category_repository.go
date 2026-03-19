package repository

import (
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/leebo/todofast-server/internal/models"
)

// CategoryRepository handles category database operations
type CategoryRepository struct {
	db *sqlx.DB
}

// NewCategoryRepository creates a new CategoryRepository
func NewCategoryRepository(db *sqlx.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// Create inserts a new category
func (r *CategoryRepository) Create(category *models.Category) error {
	query := `
		INSERT INTO categories (user_id, name, color, icon)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	err := r.db.QueryRowx(
		query,
		category.UserID,
		category.Name,
		category.Color,
		category.Icon,
	).Scan(&category.ID, &category.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create category: %w", err)
	}
	return nil
}

// FindByID finds a category by ID
func (r *CategoryRepository) FindByID(id string) (*models.Category, error) {
	category := &models.Category{}
	query := `SELECT * FROM categories WHERE id = $1`

	err := r.db.Get(category, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find category: %w", err)
	}
	return category, nil
}

// FindByUserID finds all categories for a user
func (r *CategoryRepository) FindByUserID(userID string) ([]models.Category, error) {
	var categories []models.Category
	query := `SELECT * FROM categories WHERE user_id = $1 ORDER BY created_at ASC`

	err := r.db.Select(&categories, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find categories: %w", err)
	}
	return categories, nil
}

// FindByUserIDWithCount finds all categories with task count
func (r *CategoryRepository) FindByUserIDWithCount(userID string) ([]models.CategoryWithCount, error) {
	var categories []models.CategoryWithCount
	query := `
		SELECT c.*, COUNT(t.id) as task_count
		FROM categories c
		LEFT JOIN tasks t ON c.id = t.category_id AND t.is_completed = false
		WHERE c.user_id = $1
		GROUP BY c.id
		ORDER BY c.created_at ASC
	`

	err := r.db.Select(&categories, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find categories with count: %w", err)
	}
	return categories, nil
}

// Update updates a category
func (r *CategoryRepository) Update(category *models.Category) error {
	query := `
		UPDATE categories
		SET name = $1, color = $2, icon = $3
		WHERE id = $4
	`
	result, err := r.db.Exec(
		query,
		category.Name,
		category.Color,
		category.Icon,
		category.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update category: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("category not found")
	}
	return nil
}

// Delete deletes a category
func (r *CategoryRepository) Delete(id string) error {
	query := `DELETE FROM categories WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("category not found")
	}
	return nil
}

// CountByUser counts categories for a user
func (r *CategoryRepository) CountByUser(userID string) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM categories WHERE user_id = $1`
	err := r.db.Get(&count, query, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to count categories: %w", err)
	}
	return count, nil
}
