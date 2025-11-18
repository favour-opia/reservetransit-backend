package models

import (
	"time"

	"github.com/google/uuid"
)

// TrackingEvent represents a tracking update for a shipment
type TrackingEvent struct {
	ID               uuid.UUID `bson:"id" json:"id"`
	ShipmentID       uuid.UUID `bson:"shipment_id" json:"shipment_id"`
	Status           string    `bson:"status" json:"status"`
	Location         string    `bson:"location" json:"location"`
	Description      string    `bson:"description" json:"description"`
	UpdatedByAdminID uuid.UUID `bson:"updated_by_admin_id" json:"updated_by_admin_id"`
	CreatedAt        time.Time `bson:"created_at" json:"created_at"`
}

// TrackingEventCreateRequest for adding a tracking event
type TrackingEventCreateRequest struct {
	Status      string `json:"status" binding:"required"`
	Location    string `json:"location" binding:"required,min=3"`
	Description string `json:"description" binding:"required,min=3"`
}
