package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Feedback struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name           string             `bson:"name" json:"name"`
	Email          string             `bson:"email" json:"email"`
	Phone          string             `bson:"phone,omitempty" json:"phone,omitempty"`
	Rating         int                `bson:"rating" json:"rating"`
	Type           string             `bson:"type" json:"type"`
	Message        string             `bson:"message" json:"message"`
	ShipmentNumber string             `bson:"shipment_number,omitempty" json:"shipment_number,omitempty"`
	Status         string             `bson:"status" json:"status"`
	Notes          string             `bson:"notes,omitempty" json:"notes,omitempty"`
	IsSpam         bool               `bson:"is_spam" json:"is_spam"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

type FeedbackCreateRequest struct {
	Name           string `json:"name" binding:"required,min=1,max=120"`
	Email          string `json:"email" binding:"required,email"`
	Phone          string `json:"phone"`
	Rating         int    `json:"rating" binding:"required,min=1,max=5"`
	Type           string `json:"type" binding:"required,oneof=review complaint"`
	Message        string `json:"message" binding:"required,min=5,max=2000"`
	ShipmentNumber string `json:"shipment_number"`
	HoneyPot       string `json:"website"` // honeypot
}

type FeedbackStatusUpdate struct {
	Status string `json:"status" binding:"required,oneof=new in_review resolved"`
	Notes  string `json:"notes"`
}
