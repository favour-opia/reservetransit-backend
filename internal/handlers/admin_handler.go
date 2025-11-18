package handlers

import (
	"crypto/sha1"
	"net/http"
	"reservetransit-backend/internal/models"
	"reservetransit-backend/internal/services"
	"reservetransit-backend/internal/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AdminHandler handles admin endpoints
type AdminHandler struct {
	shipmentService *services.ShipmentService
	trackingService *services.TrackingService
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(shipmentService *services.ShipmentService, trackingService *services.TrackingService) *AdminHandler {
	return &AdminHandler{
		shipmentService: shipmentService,
		trackingService: trackingService,
	}
}

// CreateShipment creates a new shipment
// POST /api/admin/shipments
func (h *AdminHandler) CreateShipment(c *gin.Context) {
	var req models.ShipmentCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Get admin ID from context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	adminID, ok := userID.(uuid.UUID)
	if !ok {
		adminIDStr, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid admin ID"})
			return
		}
		// Derive a deterministic UUID from the string user ID (e.g., Mongo ObjectID)
		h := sha1.New()
		h.Write([]byte(adminIDStr))
		hash := h.Sum(nil)
		adminID = uuid.NewHash(sha1.New(), uuid.Nil, []byte(adminIDStr), 5)
		_ = hash
	}

	shipment, err := h.shipmentService.CreateShipment(&req, adminID)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create shipment"})
		}
		return
	}

	c.JSON(http.StatusCreated, shipment)
}

// ListShipments lists all shipments
// GET /api/admin/shipments?status=pending&limit=50&offset=0
func (h *AdminHandler) ListShipments(c *gin.Context) {
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Validate limit and offset
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	response, err := h.shipmentService.ListShipments(status, limit, offset)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list shipments"})
		}
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetShipment gets a single shipment by ID
// GET /api/admin/shipments/:id
func (h *AdminHandler) GetShipment(c *gin.Context) {
	idStr := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid shipment ID"})
		return
	}

	shipment, err := h.shipmentService.GetShipmentByID(id)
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

// UpdateShipment updates a shipment
// PUT /api/admin/shipments/:id
func (h *AdminHandler) UpdateShipment(c *gin.Context) {
	idStr := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid shipment ID"})
		return
	}

	var req models.ShipmentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	shipment, err := h.shipmentService.UpdateShipment(id, &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update shipment"})
		}
		return
	}

	c.JSON(http.StatusOK, shipment)
}

// DeleteShipment deletes a shipment
// DELETE /api/admin/shipments/:id
func (h *AdminHandler) DeleteShipment(c *gin.Context) {
	idStr := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid shipment ID"})
		return
	}

	// Get admin ID from context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	adminID, ok := userID.(uuid.UUID)
	if !ok {
		adminIDStr, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid admin ID"})
			return
		}
		adminID = uuid.NewHash(sha1.New(), uuid.Nil, []byte(adminIDStr), 5)
	}

	err = h.shipmentService.CancelShipment(id, adminID)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete shipment"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Shipment deleted successfully"})
}

// AddTrackingEvent adds a tracking event to a shipment
// POST /api/admin/shipments/:id/events
func (h *AdminHandler) AddTrackingEvent(c *gin.Context) {
	idStr := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid shipment ID"})
		return
	}

	var req models.TrackingEventCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Get admin ID from context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	adminID, ok := userID.(uuid.UUID)
	if !ok {
		adminIDStr, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid admin ID"})
			return
		}
		adminID = uuid.NewHash(sha1.New(), uuid.Nil, []byte(adminIDStr), 5)
	}

	event, err := h.trackingService.AddTrackingEvent(id, adminID, &req)
	if err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add tracking event"})
		}
		return
	}

	c.JSON(http.StatusCreated, event)
}
