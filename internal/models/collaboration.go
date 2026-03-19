package models

import "time"

// Permission levels for collaboration
const (
	PermissionView   = "view"
	PermissionEdit   = "edit"
	PermissionAdmin  = "admin"
)

// Collaboration represents a task shared with another user
type Collaboration struct {
	ID         string    `json:"id" db:"id"`
	TaskID     string    `json:"task_id" db:"task_id"`
	UserID     string    `json:"user_id" db:"user_id"`
	Permission string    `json:"permission" db:"permission"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// AddCollaboratorRequest is the request body for adding a collaborator
type AddCollaboratorRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Permission string `json:"permission" binding:"required,oneof=view edit admin"`
}

// CollaborationWithUser includes user details
type CollaborationWithUser struct {
	Collaboration
	User UserResponse `json:"user"`
}
