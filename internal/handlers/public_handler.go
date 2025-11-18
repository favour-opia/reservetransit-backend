package handlers

import (
	"net/http"
	"reservetransit-backend/internal/models"
	"reservetransit-backend/internal/services"
	"reservetransit-backend/internal/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

// PublicHandler handles public endpoints
type PublicHandler struct {
	shipmentService *services.ShipmentService
	feedbackService *services.FeedbackService
}

// NewPublicHandler creates a new public handler
func NewPublicHandler(shipmentService *services.ShipmentService, feedbackService *services.FeedbackService) *PublicHandler {
	return &PublicHandler{shipmentService: shipmentService, feedbackService: feedbackService}
}

// TrackShipment retrieves shipment by tracking number
// GET /api/public/track/:trackingNumber
func (h *PublicHandler) TrackShipment(c *gin.Context) {
	trackingNumber := strings.ToUpper(strings.TrimSpace(c.Param("trackingNumber")))

	shipment, err := h.shipmentService.GetShipmentByTrackingNumber(trackingNumber)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get shipment"})
		}
		return
	}

	c.JSON(http.StatusOK, shipment)
}

// SubmitFeedback receives public feedback submissions
// POST /api/public/feedback
func (h *PublicHandler) SubmitFeedback(c *gin.Context) {
	var req models.FeedbackCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	fb, err := h.feedbackService.SubmitFeedback(&req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to submit feedback"})
		return
	}
	c.JSON(http.StatusCreated, fb)
}
