package handlers

import (
	"net/http"
	"reservetransit-backend/internal/models"
	"reservetransit-backend/internal/services"
	"reservetransit-backend/internal/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// AdminFeedbackHandler handles admin feedback endpoints
type AdminFeedbackHandler struct {
	service *services.FeedbackService
}

func NewAdminFeedbackHandler(service *services.FeedbackService) *AdminFeedbackHandler {
	return &AdminFeedbackHandler{service: service}
}

// List returns feedback with optional filters
// GET /api/admin/feedback?status=&type=&min_rating=&search=&limit=&offset=
func (h *AdminFeedbackHandler) List(c *gin.Context) {
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "50"), 10, 64)
	offset, _ := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 64)
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	minRating, _ := strconv.Atoi(c.DefaultQuery("min_rating", "0"))
	params := services.FeedbackListParams{
		Status:    c.Query("status"),
		Type:      c.Query("type"),
		MinRating: minRating,
		Search:    c.Query("search"),
		Limit:     limit,
		Offset:    offset,
	}
	items, err := h.service.ListFeedback(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list feedback"})
		return
	}
	c.JSON(http.StatusOK, items)
}

// Get a single feedback
// GET /api/admin/feedback/:id
func (h *AdminFeedbackHandler) Get(c *gin.Context) {
	id := c.Param("id")
	fb, err := h.service.GetByIDHex(id)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to load feedback"})
		return
	}
	c.JSON(http.StatusOK, fb)
}

// UpdateStatus updates feedback status/notes
// PUT /api/admin/feedback/:id/status
func (h *AdminFeedbackHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	var req models.FeedbackStatusUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	if err := h.service.UpdateStatus(id, req.Status, req.Notes); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to update status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Updated"})
}
