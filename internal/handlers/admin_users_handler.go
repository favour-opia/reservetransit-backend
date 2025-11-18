package handlers

import (
	"net/http"
	"reservetransit-backend/internal/services"
	"reservetransit-backend/internal/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// AdminUsersHandler handles admin user management
type AdminUsersHandler struct {
	authService *services.AuthService
}

func NewAdminUsersHandler(authService *services.AuthService) *AdminUsersHandler {
	return &AdminUsersHandler{authService: authService}
}

// ListAdmins lists active admins with pagination
// GET /api/admin/users?limit=50&offset=0
func (h *AdminUsersHandler) ListAdmins(c *gin.Context) {
	limit64, err := strconv.ParseInt(c.DefaultQuery("limit", "50"), 10, 64)
	if err != nil {
		limit64 = 50
	}
	offset64, err := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 64)
	if err != nil {
		offset64 = 0
	}
	if limit64 < 1 || limit64 > 100 {
		limit64 = 50
	}
	if offset64 < 0 {
		offset64 = 0
	}
	users, err := h.authService.ListUsers(limit64, offset64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list users"})
		return
	}
	c.JSON(http.StatusOK, users)
}

// CreateAdmin creates a new admin/super_admin
// POST /api/admin/users
func (h *AdminUsersHandler) CreateAdmin(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
		FullName string `json:"full_name" binding:"required,min=3"`
		Role     string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	user, err := h.authService.CreateAdmin(req.Email, req.Password, req.FullName, req.Role)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create admin"})
		return
	}
	c.JSON(http.StatusCreated, user)
}

// UpdateRole updates a user's role
// PUT /api/admin/users/:id/role
func (h *AdminUsersHandler) UpdateRole(c *gin.Context) {
	userID := c.Param("id")
	var req struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	// Prevent demoting oneself
	currentUserIDVal, _ := c.Get("userID")
	currentUserID, _ := currentUserIDVal.(string)
	if userID == currentUserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You cannot change your own role"})
		return
	}
	// Ensure not demoting the last super_admin
	// Last super_admin protection is handled in the service
	if err := h.authService.UpdateUserRole(userID, req.Role); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to update role"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Role updated"})
}

// SetPassword sets a password for a user (super_admin only)
// PUT /api/admin/users/:id/password
func (h *AdminUsersHandler) SetPassword(c *gin.Context) {
	userID := c.Param("id")
	var req struct {
		Password string `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	if err := h.authService.SetPasswordForUser(userID, req.Password); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to set password"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Password updated"})
}
