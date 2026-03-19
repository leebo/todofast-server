package repository

import (
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/leebo/todofast-server/internal/models"
)

// TaskRepository handles task database operations
type TaskRepository struct {
	db *sqlx.DB
}

// NewTaskRepository creates a new TaskRepository
func NewTaskRepository(db *sqlx.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// Create inserts a new task
func (r *TaskRepository) Create(task *models.Task) error {
	query := `
		INSERT INTO tasks (user_id, category_id, title, description, priority, due_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, is_completed, created_at, updated_at
	`
	err := r.db.QueryRowx(
		query,
		task.UserID,
		task.CategoryID,
		task.Title,
		task.Description,
		task.Priority,
		task.DueDate,
	).Scan(&task.ID, &task.IsCompleted, &task.CreatedAt, &task.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}
	return nil
}

// FindByID finds a task by ID
func (r *TaskRepository) FindByID(id string) (*models.Task, error) {
	task := &models.Task{}
	query := `SELECT * FROM tasks WHERE id = $1`

	err := r.db.Get(task, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find task: %w", err)
	}
	return task, nil
}

// FindByUserID finds all tasks for a user
func (r *TaskRepository) FindByUserID(userID string, includeCompleted bool) ([]models.Task, error) {
	var tasks []models.Task
	var query string
	var args []interface{}

	if includeCompleted {
		query = `SELECT * FROM tasks WHERE user_id = $1 ORDER BY created_at DESC`
		args = []interface{}{userID}
	} else {
		query = `SELECT * FROM tasks WHERE user_id = $1 AND is_completed = false ORDER BY created_at DESC`
		args = []interface{}{userID}
	}

	err := r.db.Select(&tasks, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to find tasks: %w", err)
	}
	return tasks, nil
}

// FindByCategory finds all tasks in a category
func (r *TaskRepository) FindByCategory(categoryID string) ([]models.Task, error) {
	var tasks []models.Task
	query := `SELECT * FROM tasks WHERE category_id = $1 ORDER BY created_at DESC`

	err := r.db.Select(&tasks, query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to find tasks by category: %w", err)
	}
	return tasks, nil
}

// Update updates a task
func (r *TaskRepository) Update(task *models.Task) error {
	query := `
		UPDATE tasks
		SET title = $1, description = $2, category_id = $3, 
		    is_completed = $4, priority = $5, due_date = $6
		WHERE id = $7
		RETURNING updated_at
	`
	err := r.db.QueryRowx(
		query,
		task.Title,
		task.Description,
		task.CategoryID,
		task.IsCompleted,
		task.Priority,
		task.DueDate,
		task.ID,
	).Scan(&task.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}
	return nil
}

// Delete deletes a task
func (r *TaskRepository) Delete(id string) error {
	query := `DELETE FROM tasks WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("task not found")
	}
	return nil
}

// CountByUser counts tasks for a user
func (r *TaskRepository) CountByUser(userID string) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM tasks WHERE user_id = $1`
	err := r.db.Get(&count, query, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to count tasks: %w", err)
	}
	return count, nil
}

// FindDueSoon finds tasks due within the specified hours
func (r *TaskRepository) FindDueSoon(userID string, hours int) ([]models.Task, error) {
	var tasks []models.Task
	query := `
		SELECT * FROM tasks 
		WHERE user_id = $1 
		  AND is_completed = false 
		  AND due_date IS NOT NULL 
		  AND due_date <= NOW() + INTERVAL '1 hour' * $2
		ORDER BY due_date ASC
	`
	err := r.db.Select(&tasks, query, userID, hours)
	if err != nil {
		return nil, fmt.Errorf("failed to find due tasks: %w", err)
	}
	return tasks, nil
}
