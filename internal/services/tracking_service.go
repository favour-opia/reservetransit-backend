package services

import (
	"reservetransit-backend/internal/models"
	"reservetransit-backend/internal/repositories"
	"reservetransit-backend/internal/utils"
	"time"

	"github.com/google/uuid"
)

// TrackingService handles tracking logic
type TrackingService struct {
	trackingRepo *repositories.TrackingRepository
	shipmentRepo *repositories.ShipmentRepository
	emailService *EmailService
}

// NewTrackingService creates a new tracking service
func NewTrackingService(trackingRepo *repositories.TrackingRepository, shipmentRepo *repositories.ShipmentRepository, emailService *EmailService) *TrackingService {
	return &TrackingService{
		trackingRepo: trackingRepo,
		shipmentRepo: shipmentRepo,
		emailService: emailService,
	}
}

// AddTrackingEvent adds a tracking event and updates shipment status
func (s *TrackingService) AddTrackingEvent(shipmentID uuid.UUID, adminID uuid.UUID, req *models.TrackingEventCreateRequest) (*models.TrackingEvent, error) {
	// Get shipment
	shipment, err := s.shipmentRepo.GetShipmentByID(shipmentID)
	if err != nil {
		return nil, utils.NewAppError(500, "Database error", err.Error())
	}

	if shipment == nil {
		return nil, utils.NewAppError(404, "Shipment not found", "")
	}

	// Validate status
	validStatuses := []string{
		models.StatusPending,
		models.StatusPickedUp,
		models.StatusInTransit,
		models.StatusOutForDelivery,
		models.StatusDelivered,
		models.StatusFailed,
	}

	isValid := false
	for _, valid := range validStatuses {
		if req.Status == valid {
			isValid = true
			break
		}
	}

	if !isValid {
		return nil, utils.NewAppError(400, "Invalid status", "")
	}

	// Create tracking event
	event := &models.TrackingEvent{
		ShipmentID:       shipmentID,
		Status:           req.Status,
		Location:         req.Location,
		Description:      req.Description,
		UpdatedByAdminID: adminID,
	}

	if err := s.trackingRepo.AddTrackingEvent(event); err != nil {
		return nil, utils.NewAppError(500, "Failed to add tracking event", err.Error())
	}

	// Update shipment status
	oldStatus := shipment.Status
	if err := s.shipmentRepo.UpdateShipmentStatus(shipmentID, req.Status); err != nil {
		return nil, utils.NewAppError(500, "Failed to update shipment status", err.Error())
	}

	// Record status change
	s.trackingRepo.AddStatusHistory(shipmentID, adminID, oldStatus, req.Status, "")

	// Send notification email if enabled and status is not pending
	if s.emailService != nil && shipment.NotifyOnStatusChange && shipment.RecipientEmail != "" && req.Status != models.StatusPending {
		brand := "FD Tracking"
		subject := "Your shipment " + shipment.TrackingNumber + " is " + req.Status
		summary := "Latest update: " + req.Description
		footer := "Need help? Reply to this email."
		html := s.emailService.RenderShipmentStatusHTML(brand, shipment.TrackingNumber, req.Status, summary, footer)
		if _, err := s.emailService.Send(shipment.RecipientEmail, subject, html); err != nil {
			status := "send_failed"
			shipment.LastEmailStatus = &status
		} else {
			now := time.Now().UTC()
			status := "sent"
			shipment.LastEmailSentAt = &now
			shipment.LastEmailStatus = &status
		}
		// Persist observability fields
		if err := s.shipmentRepo.UpdateShipment(shipment); err != nil {
			utils.LogError("Failed to persist email observability: %v", err)
		}
	}

	return event, nil
}

// GetTrackingHistory retrieves tracking history for a shipment
func (s *TrackingService) GetTrackingHistory(shipmentID uuid.UUID) ([]models.TrackingEvent, error) {
	events, err := s.trackingRepo.GetTrackingHistory(shipmentID)
	if err != nil {
		return nil, utils.NewAppError(500, "Database error", err.Error())
	}

	return events, nil
}
