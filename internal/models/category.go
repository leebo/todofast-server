package models

import "time"

// Default colors for categories
var DefaultCategoryColors = []string{
	"#007AFF", // Blue
	"#34C759", // Green
	"#FF9500", // Orange
	"#FF3B30", // Red
	"#AF52DE", // Purple
	"#FF2D55", // Pink
	"#5856D6", // Indigo
	"#64D2FF", // Teal
}

// Category represents a task category
type Category struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Name      string    `json:"name" db:"name"`
	Color     string    `json:"color" db:"color"`
	Icon      string    `json:"icon" db:"icon"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// CreateCategoryRequest is the request body for creating a category
type CreateCategoryRequest struct {
	Name  string `json:"name" binding:"required"`
	Color string `json:"color"`
	Icon  string `json:"icon"`
}

// UpdateCategoryRequest is the request body for updating a category
type UpdateCategoryRequest struct {
	Name  *string `json:"name"`
	Color *string `json:"color"`
	Icon  *string `json:"icon"`
}

// CategoryWithCount includes task count
type CategoryWithCount struct {
	Category
	TaskCount int `json:"task_count"`
}
