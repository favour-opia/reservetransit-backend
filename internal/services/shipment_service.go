package services

import (
	"reservetransit-backend/internal/models"
	"reservetransit-backend/internal/repositories"
	"reservetransit-backend/internal/utils"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

// ShipmentService handles shipment business logic
type ShipmentService struct {
	shipmentRepo *repositories.ShipmentRepository
	trackingRepo *repositories.TrackingRepository
	sequence     int64
	emailService *EmailService
}

// NewShipmentService creates a new shipment service
func NewShipmentService(shipmentRepo *repositories.ShipmentRepository, trackingRepo *repositories.TrackingRepository, emailService *EmailService) *ShipmentService {
	return &ShipmentService{
		shipmentRepo: shipmentRepo,
		trackingRepo: trackingRepo,
		sequence:     0,
		emailService: emailService,
	}
}

// CreateShipment creates a new shipment and returns tracking number
func (s *ShipmentService) CreateShipment(req *models.ShipmentCreateRequest, adminID uuid.UUID) (*models.Shipment, error) {
	// Generate unique tracking number
	atomic.AddInt64(&s.sequence, 1)
	trackingNumber := utils.GenerateTrackingNumber(atomic.LoadInt64(&s.sequence))

	shipment := &models.Shipment{
		TrackingNumber:       trackingNumber,
		SenderName:           req.SenderName,
		SenderAddress:        req.SenderAddress,
		RecipientName:        req.RecipientName,
		RecipientAddress:     req.RecipientAddress,
		Status:               models.StatusPending,
		CreatedByAdminID:     adminID,
		ExpectedDeliveryDate: req.ExpectedDeliveryDate,
		WeightKg:             req.WeightKg,
		Contents:             req.Contents,
		RecipientEmail:       req.RecipientEmail,
	}

	// Default notify flag to true if not provided
	if req.NotifyOnStatusChange == nil {
		shipment.NotifyOnStatusChange = true
	} else {
		shipment.NotifyOnStatusChange = *req.NotifyOnStatusChange
	}

	if err := s.shipmentRepo.CreateShipment(shipment); err != nil {
		return nil, utils.NewAppError(500, "Failed to create shipment", err.Error())
	}

	// Add initial tracking event
	event := &models.TrackingEvent{
		ShipmentID:       shipment.ID,
		Status:           models.StatusPending,
		Location:         "Origin",
		Description:      "Shipment created",
		UpdatedByAdminID: adminID,
	}
	if err := s.trackingRepo.AddTrackingEvent(event); err != nil {
		return nil, utils.NewAppError(500, "Failed to add tracking event", err.Error())
	}

	return shipment, nil
}

// GetShipmentByTrackingNumber retrieves shipment by tracking number (public)
func (s *ShipmentService) GetShipmentByTrackingNumber(trackingNumber string) (*models.Shipment, error) {
	// Validate tracking number format
	if err := utils.ValidateTrackingNumberFormat(trackingNumber); err != nil {
		return nil, err
	}

	shipment, err := s.shipmentRepo.GetShipmentByTrackingNumber(trackingNumber)
	if err != nil {
		return nil, utils.NewAppError(500, "Database error", err.Error())
	}

	if shipment == nil {
		return nil, utils.NewAppError(404, "Shipment not found", "")
	}

	// Get tracking events
	events, err := s.trackingRepo.GetTrackingHistory(shipment.ID)
	if err != nil {
		utils.LogError("Failed to get tracking events: %v", err)
		events = []models.TrackingEvent{}
	}
	shipment.Events = events

	return shipment, nil
}

// GetShipmentByID retrieves shipment by ID (admin)
func (s *ShipmentService) GetShipmentByID(id uuid.UUID) (*models.Shipment, error) {
	shipment, err := s.shipmentRepo.GetShipmentByID(id)
	if err != nil {
		return nil, utils.NewAppError(500, "Database error", err.Error())
	}

	if shipment == nil {
		return nil, utils.NewAppError(404, "Shipment not found", "")
	}

	// Get tracking events
	events, err := s.trackingRepo.GetTrackingHistory(shipment.ID)
	if err != nil {
		utils.LogError("Failed to get tracking events: %v", err)
		events = []models.TrackingEvent{}
	}
	shipment.Events = events

	return shipment, nil
}

// ListShipments retrieves all shipments
func (s *ShipmentService) ListShipments(status string, limit, offset int) (*models.ShipmentListResponse, error) {
	shipments, total, err := s.shipmentRepo.ListShipments(status, limit, offset)
	if err != nil {
		return nil, utils.NewAppError(500, "Database error", err.Error())
	}

	return &models.ShipmentListResponse{
		Data:  shipments,
		Total: total,
		Limit: limit,
		Skip:  offset,
	}, nil
}

// UpdateShipment updates shipment details
func (s *ShipmentService) UpdateShipment(id uuid.UUID, req *models.ShipmentUpdateRequest) (*models.Shipment, error) {
	shipment, err := s.shipmentRepo.GetShipmentByID(id)
	if err != nil {
		return nil, utils.NewAppError(500, "Database error", err.Error())
	}

	if shipment == nil {
		return nil, utils.NewAppError(404, "Shipment not found", "")
	}

	// Update fields
	if req.RecipientName != "" {
		shipment.RecipientName = req.RecipientName
	}
	if req.RecipientAddress != "" {
		shipment.RecipientAddress = req.RecipientAddress
	}
	if req.ExpectedDeliveryDate != nil {
		shipment.ExpectedDeliveryDate = req.ExpectedDeliveryDate
	}
	if req.WeightKg != nil {
		shipment.WeightKg = req.WeightKg
	}
	if req.Contents != nil {
		shipment.Contents = req.Contents
	}
	if req.RecipientEmail != nil {
		shipment.RecipientEmail = *req.RecipientEmail
	}
	if req.NotifyOnStatusChange != nil {
		shipment.NotifyOnStatusChange = *req.NotifyOnStatusChange
	}

	if err := s.shipmentRepo.UpdateShipment(shipment); err != nil {
		return nil, utils.NewAppError(500, "Failed to update shipment", err.Error())
	}

	return shipment, nil
}

// CancelShipment cancels a shipment
func (s *ShipmentService) CancelShipment(id uuid.UUID, adminID uuid.UUID) error {
	shipment, err := s.shipmentRepo.GetShipmentByID(id)
	if err != nil {
		return utils.NewAppError(500, "Database error", err.Error())
	}

	if shipment == nil {
		return utils.NewAppError(404, "Shipment not found", "")
	}

	// Can only cancel pending shipments
	if shipment.Status != models.StatusPending {
		return utils.NewAppError(400, "Can only cancel pending shipments", "")
	}

	// Update status
	if err := s.shipmentRepo.UpdateShipmentStatus(id, models.StatusCancelled); err != nil {
		return utils.NewAppError(500, "Failed to cancel shipment", err.Error())
	}

	// Record status change
	s.trackingRepo.AddStatusHistory(id, adminID, shipment.Status, models.StatusCancelled, "Shipment cancelled")

	// Send cancellation email
	if s.emailService != nil && shipment.NotifyOnStatusChange && shipment.RecipientEmail != "" {
		brand := "FD Tracking"
		subject := "Your shipment " + shipment.TrackingNumber + " is cancelled"
		summary := "We’re sorry, your shipment has been cancelled."
		footer := "Need help? Reply to this email."
		html := s.emailService.RenderShipmentStatusHTML(brand, shipment.TrackingNumber, models.StatusCancelled, summary, footer)
		if _, err := s.emailService.Send(shipment.RecipientEmail, subject, html); err != nil {
			status := "send_failed"
			shipment.LastEmailStatus = &status
		} else {
			now := time.Now().UTC()
			status := "sent"
			shipment.LastEmailSentAt = &now
			shipment.LastEmailStatus = &status
		}
		_ = s.shipmentRepo.UpdateShipment(shipment)
	}

	return nil
}
