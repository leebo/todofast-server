package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/leebo/todofast-server/internal/models"
	"github.com/leebo/todofast-server/internal/repository"
)

// TaskHandler handles task requests
type TaskHandler struct {
	taskRepo *repository.TaskRepository
}

// NewTaskHandler creates a new TaskHandler
func NewTaskHandler(taskRepo *repository.TaskRepository) *TaskHandler {
	return &TaskHandler{taskRepo: taskRepo}
}

// List returns all tasks for the current user
func (h *TaskHandler) List(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	includeCompleted := c.Query("completed") == "true"
	
	tasks, err := h.taskRepo.FindByUserID(userID.(string), includeCompleted)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tasks"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tasks": tasks})
}

// Get returns a single task
func (h *TaskHandler) Get(c *gin.Context) {
	taskID := c.Param("id")
	userID, _ := c.Get("user_id")

	task, err := h.taskRepo.FindByID(taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch task"})
		return
	}
	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	// Check ownership
	if task.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// Create creates a new task
func (h *TaskHandler) Create(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task := &models.Task{
		UserID:      userID.(string),
		Title:       req.Title,
		Description: req.Description,
		CategoryID:  req.CategoryID,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
	}

	if task.Priority == 0 {
		task.Priority = models.PriorityMedium
	}

	if err := h.taskRepo.Create(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// Update updates a task
func (h *TaskHandler) Update(c *gin.Context) {
	taskID := c.Param("id")
	userID, _ := c.Get("user_id")

	// Check ownership
	existingTask, err := h.taskRepo.FindByID(taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch task"})
		return
	}
	if existingTask == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	if existingTask.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	var req models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Apply updates
	if req.Title != nil {
		existingTask.Title = *req.Title
	}
	if req.Description != nil {
		existingTask.Description = *req.Description
	}
	if req.CategoryID != nil {
		existingTask.CategoryID = req.CategoryID
	}
	if req.IsCompleted != nil {
		existingTask.IsCompleted = *req.IsCompleted
	}
	if req.Priority != nil {
		existingTask.Priority = *req.Priority
	}
	if req.DueDate != nil {
		existingTask.DueDate = req.DueDate
	}

	if err := h.taskRepo.Update(existingTask); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
		return
	}

	c.JSON(http.StatusOK, existingTask)
}

// Delete deletes a task
func (h *TaskHandler) Delete(c *gin.Context) {
	taskID := c.Param("id")
	userID, _ := c.Get("user_id")

	// Check ownership
	existingTask, err := h.taskRepo.FindByID(taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch task"})
		return
	}
	if existingTask == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	if existingTask.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	if err := h.taskRepo.Delete(taskID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
}

// ToggleComplete toggles task completion status
func (h *TaskHandler) ToggleComplete(c *gin.Context) {
	taskID := c.Param("id")
	userID, _ := c.Get("user_id")

	task, err := h.taskRepo.FindByID(taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch task"})
		return
	}
	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	if task.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	task.IsCompleted = !task.IsCompleted
	if err := h.taskRepo.Update(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
		return
	}

	c.JSON(http.StatusOK, task)
}
