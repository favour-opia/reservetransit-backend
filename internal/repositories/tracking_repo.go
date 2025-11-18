package repositories

import (
	"context"
	"reservetransit-backend/internal/models"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// TrackingRepository handles tracking events in MongoDB
type TrackingRepository struct {
	eventsCol  *mongo.Collection
	historyCol *mongo.Collection
}

// NewTrackingRepository creates a new tracking repository
func NewTrackingRepository(eventsCol, historyCol *mongo.Collection) *TrackingRepository {
	// Ensure index on shipment_id and created_at for events
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, _ = eventsCol.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "shipment_id", Value: 1}}},
		{Keys: bson.D{{Key: "created_at", Value: -1}}},
	})
	return &TrackingRepository{eventsCol: eventsCol, historyCol: historyCol}
}

// AddTrackingEvent adds a new tracking event (matches service signature)
func (r *TrackingRepository) AddTrackingEvent(event *models.TrackingEvent) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	now := time.Now().UTC()
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	event.CreatedAt = now

	doc := bson.M{
		"id":                  event.ID.String(),
		"shipment_id":         event.ShipmentID.String(),
		"status":              event.Status,
		"location":            event.Location,
		"description":         event.Description,
		"updated_by_admin_id": event.UpdatedByAdminID.String(),
		"created_at":          event.CreatedAt,
	}
	_, err := r.eventsCol.InsertOne(ctx, doc)
	return err
}

// GetTrackingHistory retrieves all tracking events for a shipment (matches service signature)
func (r *TrackingRepository) GetTrackingHistory(shipmentID uuid.UUID) ([]models.TrackingEvent, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cur, err := r.eventsCol.Find(ctx, bson.M{"shipment_id": shipmentID.String()}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	events := make([]models.TrackingEvent, 0, 16)
	for cur.Next(ctx) {
		var m bson.M
		if err := cur.Decode(&m); err != nil {
			return nil, err
		}
		e := models.TrackingEvent{}
		if v, ok := m["id"].(string); ok {
			if id, err := uuid.Parse(v); err == nil {
				e.ID = id
			}
		}
		if v, ok := m["shipment_id"].(string); ok {
			if id, err := uuid.Parse(v); err == nil {
				e.ShipmentID = id
			}
		}
		if v, ok := m["status"].(string); ok {
			e.Status = v
		}
		if v, ok := m["location"].(string); ok {
			e.Location = v
		}
		if v, ok := m["description"].(string); ok {
			e.Description = v
		}
		if v, ok := m["updated_by_admin_id"].(string); ok {
			if id, err := uuid.Parse(v); err == nil {
				e.UpdatedByAdminID = id
			}
		}
		if v, ok := m["created_at"].(time.Time); ok {
			e.CreatedAt = v
		}
		events = append(events, e)
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

// AddStatusHistory records status change in history (matches service signature)
func (r *TrackingRepository) AddStatusHistory(shipmentID, adminID uuid.UUID, fromStatus, toStatus, reason string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	doc := bson.M{
		"shipment_id":         shipmentID.String(),
		"from_status":         fromStatus,
		"to_status":           toStatus,
		"changed_by_admin_id": adminID.String(),
		"reason":              reason,
		"created_at":          time.Now().UTC(),
	}
	_, err := r.historyCol.InsertOne(ctx, doc)
	return err
}
