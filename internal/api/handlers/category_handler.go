package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/leebo/todofast-server/internal/models"
	"github.com/leebo/todofast-server/internal/repository"
)

// CategoryHandler handles category requests
type CategoryHandler struct {
	categoryRepo *repository.CategoryRepository
}

// NewCategoryHandler creates a new CategoryHandler
func NewCategoryHandler(categoryRepo *repository.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{categoryRepo: categoryRepo}
}

// List returns all categories for the current user
func (h *CategoryHandler) List(c *gin.Context) {
	userID, _ := c.Get("user_id")

	withCount := c.Query("with_count") == "true"

	if withCount {
		categories, err := h.categoryRepo.FindByUserIDWithCount(userID.(string))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch categories"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"categories": categories})
		return
	}

	categories, err := h.categoryRepo.FindByUserID(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch categories"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"categories": categories})
}

// Get returns a single category
func (h *CategoryHandler) Get(c *gin.Context) {
	categoryID := c.Param("id")
	userID, _ := c.Get("user_id")

	category, err := h.categoryRepo.FindByID(categoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch category"})
		return
	}
	if category == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	if category.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	c.JSON(http.StatusOK, category)
}

// Create creates a new category
func (h *CategoryHandler) Create(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req models.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category := &models.Category{
		UserID: userID.(string),
		Name:   req.Name,
		Color:  req.Color,
		Icon:   req.Icon,
	}

	// Set defaults
	if category.Color == "" {
		category.Color = models.DefaultCategoryColors[0]
	}
	if category.Icon == "" {
		category.Icon = "folder"
	}

	if err := h.categoryRepo.Create(category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create category"})
		return
	}

	c.JSON(http.StatusCreated, category)
}

// Update updates a category
func (h *CategoryHandler) Update(c *gin.Context) {
	categoryID := c.Param("id")
	userID, _ := c.Get("user_id")

	// Check ownership
	existingCategory, err := h.categoryRepo.FindByID(categoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch category"})
		return
	}
	if existingCategory == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}
	if existingCategory.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	var req models.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Apply updates
	if req.Name != nil {
		existingCategory.Name = *req.Name
	}
	if req.Color != nil {
		existingCategory.Color = *req.Color
	}
	if req.Icon != nil {
		existingCategory.Icon = *req.Icon
	}

	if err := h.categoryRepo.Update(existingCategory); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update category"})
		return
	}

	c.JSON(http.StatusOK, existingCategory)
}

// Delete deletes a category
func (h *CategoryHandler) Delete(c *gin.Context) {
	categoryID := c.Param("id")
	userID, _ := c.Get("user_id")

	// Check ownership
	existingCategory, err := h.categoryRepo.FindByID(categoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch category"})
		return
	}
	if existingCategory == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}
	if existingCategory.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	if err := h.categoryRepo.Delete(categoryID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete category"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category deleted"})
}
