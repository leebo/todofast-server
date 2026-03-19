package models

import "time"

// Priority levels for tasks
const (
	PriorityLow    = 0
	PriorityMedium = 1
	PriorityHigh   = 2
)

// Task represents a todo task
type Task struct {
	ID          string     `json:"id" db:"id"`
	UserID      string     `json:"user_id" db:"user_id"`
	CategoryID  *string    `json:"category_id" db:"category_id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description" db:"description"`
	IsCompleted bool       `json:"is_completed" db:"is_completed"`
	Priority    int        `json:"priority" db:"priority"`
	DueDate     *time.Time `json:"due_date" db:"due_date"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// CreateTaskRequest is the request body for creating a task
type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	CategoryID  *string    `json:"category_id"`
	Priority    int        `json:"priority"`
	DueDate     *time.Time `json:"due_date"`
}

// UpdateTaskRequest is the request body for updating a task
type UpdateTaskRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	CategoryID  *string    `json:"category_id"`
	IsCompleted *bool      `json:"is_completed"`
	Priority    *int       `json:"priority"`
	DueDate     *time.Time `json:"due_date"`
}

// TaskWithDetails includes category and collaborators info
type TaskWithDetails struct {
	Task
	Category      *Category      `json:"category,omitempty"`
	Collaborators []UserResponse `json:"collaborators,omitempty"`
	CommentCount  int            `json:"comment_count"`
}
