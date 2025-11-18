package models

import (
	"time"

	"github.com/google/uuid"
)

// ShipmentStatus enum
const (
	StatusPending        = "pending"
	StatusPickedUp       = "picked_up"
	StatusInTransit      = "in_transit"
	StatusOutForDelivery = "out_for_delivery"
	StatusDelivered      = "delivered"
	StatusCancelled      = "cancelled"
	StatusFailed         = "failed"
)

// Shipment represents a shipment/package
type Shipment struct {
	ID                   uuid.UUID       `bson:"id" json:"id"`
	TrackingNumber       string          `bson:"tracking_number" json:"tracking_number"`
	SenderName           string          `bson:"sender_name" json:"sender_name"`
	SenderAddress        string          `bson:"sender_address" json:"sender_address"`
	RecipientName        string          `bson:"recipient_name" json:"recipient_name"`
	RecipientAddress     string          `bson:"recipient_address" json:"recipient_address"`
	Status               string          `bson:"status" json:"status"`
	CreatedByAdminID     uuid.UUID       `bson:"created_by_admin_id" json:"created_by_admin_id"`
	CreatedAt            time.Time       `bson:"created_at" json:"created_at"`
	UpdatedAt            time.Time       `bson:"updated_at" json:"updated_at"`
	ExpectedDeliveryDate *time.Time      `bson:"expected_delivery_date" json:"expected_delivery_date"`
	WeightKg             *float64        `bson:"weight_kg" json:"weight_kg"`
	Contents             *string         `bson:"contents" json:"contents"`
	Events               []TrackingEvent `bson:"events,omitempty" json:"events,omitempty"`
	RecipientEmail       string          `bson:"recipient_email" json:"recipient_email"`
	NotifyOnStatusChange bool            `bson:"notify_on_status_change" json:"notify_on_status_change"`
	LastEmailSentAt      *time.Time      `bson:"last_email_sent_at" json:"last_email_sent_at"`
	LastEmailStatus      *string         `bson:"last_email_status" json:"last_email_status"`
}

// ShipmentCreateRequest for creating a shipment
type ShipmentCreateRequest struct {
	SenderName           string     `bson:"sender_name" json:"sender_name" binding:"required,min=3"`
	SenderAddress        string     `bson:"sender_address" json:"sender_address" binding:"required,min=5"`
	RecipientName        string     `bson:"recipient_name" json:"recipient_name" binding:"required,min=3"`
	RecipientAddress     string     `bson:"recipient_address" json:"recipient_address" binding:"required,min=5"`
	ExpectedDeliveryDate *time.Time `bson:"expected_delivery_date" json:"expected_delivery_date"`
	WeightKg             *float64   `bson:"weight_kg" json:"weight_kg"`
	Contents             *string    `bson:"contents" json:"contents"`
	RecipientEmail       string     `bson:"recipient_email" json:"recipient_email"`
	NotifyOnStatusChange *bool      `bson:"notify_on_status_change" json:"notify_on_status_change"`
}

// ShipmentUpdateRequest for updating a shipment
type ShipmentUpdateRequest struct {
	RecipientName        string     `bson:"recipient_name" json:"recipient_name"`
	RecipientAddress     string     `bson:"recipient_address" json:"recipient_address"`
	ExpectedDeliveryDate *time.Time `bson:"expected_delivery_date" json:"expected_delivery_date"`
	WeightKg             *float64   `bson:"weight_kg" json:"weight_kg"`
	Contents             *string    `bson:"contents" json:"contents"`
	RecipientEmail       *string    `bson:"recipient_email" json:"recipient_email"`
	NotifyOnStatusChange *bool      `bson:"notify_on_status_change" json:"notify_on_status_change"`
}

// ShipmentListResponse with pagination
type ShipmentListResponse struct {
	Data  []Shipment `json:"data"`
	Total int64      `json:"total"`
	Limit int        `json:"limit"`
	Skip  int        `json:"skip"`
}
