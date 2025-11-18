package repositories

import (
	"context"
	"errors"
	"fmt"
	"reservetransit-backend/internal/models"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ShipmentRepository struct {
	col *mongo.Collection
}

// ListShipments retrieves shipments with optional status filter and pagination (service API)
func (r *ShipmentRepository) ListShipments(status string, limit, offset int) ([]models.Shipment, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	filter := bson.M{}
	if status != "" {
		filter["status"] = status
	}

	total, err := r.col.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(int64(limit)).SetSkip(int64(offset))
	cur, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)

	results := make([]models.Shipment, 0, limit)
	for cur.Next(ctx) {
		var m bson.M
		if err := cur.Decode(&m); err != nil {
			return nil, 0, err
		}
		s, err := mapShipmentFromBSON(m)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, *s)
	}
	if err := cur.Err(); err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// NewShipmentRepository creates a new shipment repository backed by Mongo
func NewShipmentRepository(col *mongo.Collection) *ShipmentRepository {
	return &ShipmentRepository{col: col}
}

// CreateShipment creates a new shipment
func (r *ShipmentRepository) CreateShipment(shipment *models.Shipment) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	now := time.Now().UTC()
	if shipment.ID == uuid.Nil {
		shipment.ID = uuid.New()
	}
	shipment.CreatedAt = now
	shipment.UpdatedAt = now

	doc := bson.M{
		"id":                      shipment.ID.String(),
		"tracking_number":         shipment.TrackingNumber,
		"sender_name":             shipment.SenderName,
		"sender_address":          shipment.SenderAddress,
		"recipient_name":          shipment.RecipientName,
		"recipient_address":       shipment.RecipientAddress,
		"status":                  shipment.Status,
		"created_by_admin_id":     shipment.CreatedByAdminID.String(),
		"created_at":              shipment.CreatedAt,
		"updated_at":              shipment.UpdatedAt,
		"expected_delivery_date":  shipment.ExpectedDeliveryDate,
		"weight_kg":               shipment.WeightKg,
		"contents":                shipment.Contents,
		"recipient_email":         shipment.RecipientEmail,
		"notify_on_status_change": shipment.NotifyOnStatusChange,
		"last_email_sent_at":      shipment.LastEmailSentAt,
		"last_email_status":       shipment.LastEmailStatus,
	}

	_, err := r.col.InsertOne(ctx, doc)
	return err
}

// GetShipmentByTrackingNumber retrieves shipment by tracking number (public)
func (r *ShipmentRepository) GetShipmentByTrackingNumber(trackingNumber string) (*models.Shipment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var doc bson.M
	err := r.col.FindOne(ctx, bson.M{"tracking_number": trackingNumber}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return mapShipmentFromBSON(doc)
}

// GetShipmentByID retrieves shipment by ID (admin)
func (r *ShipmentRepository) GetShipmentByID(id uuid.UUID) (*models.Shipment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var doc bson.M
	err := r.col.FindOne(ctx, bson.M{"id": id.String()}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return mapShipmentFromBSON(doc)
}

// GetAllShipments retrieves all shipments with pagination and filtering
func (r *ShipmentRepository) GetAllShipments(ctx context.Context, filter bson.M, limit int64, offset int64) ([]*models.Shipment, int64, error) {
	// Get total count
	total, err := r.col.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Fetch shipments with pagination
	opts := options.Find().
		SetSkip(offset).
		SetLimit(limit).
		SetSort(bson.M{"created_at": -1})

	cursor, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var shipments []*models.Shipment
	err = cursor.All(ctx, &shipments)
	if err != nil {
		return nil, 0, err
	}

	return shipments, total, nil
}

// UpdateShipment updates a shipment
func (r *ShipmentRepository) UpdateShipment(shipment *models.Shipment) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	shipment.UpdatedAt = time.Now().UTC()
	update := bson.M{
		"$set": bson.M{
			"recipient_name":          shipment.RecipientName,
			"recipient_address":       shipment.RecipientAddress,
			"expected_delivery_date":  shipment.ExpectedDeliveryDate,
			"weight_kg":               shipment.WeightKg,
			"contents":                shipment.Contents,
			"recipient_email":         shipment.RecipientEmail,
			"notify_on_status_change": shipment.NotifyOnStatusChange,
			"last_email_sent_at":      shipment.LastEmailSentAt,
			"last_email_status":       shipment.LastEmailStatus,
			"updated_at":              shipment.UpdatedAt,
		},
	}
	_, err := r.col.UpdateOne(ctx, bson.M{"id": shipment.ID.String()}, update)
	return err
}

// UpdateShipmentStatus updates shipment status
func (r *ShipmentRepository) UpdateShipmentStatus(id uuid.UUID, status string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	update := bson.M{"$set": bson.M{"status": status, "updated_at": time.Now().UTC()}}
	_, err := r.col.UpdateOne(ctx, bson.M{"id": id.String()}, update)
	return err
}

// DeleteShipment deletes a shipment (hard delete)
func (r *ShipmentRepository) DeleteShipment(id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.col.DeleteOne(ctx, bson.M{"id": id.String()})
	return err
}

// GetShipmentsByStatus retrieves shipments by status
func (r *ShipmentRepository) GetShipmentsByStatus(ctx context.Context, status string, limit int64, offset int64) ([]*models.Shipment, error) {
	opts := options.Find().
		SetSkip(offset).
		SetLimit(limit).
		SetSort(bson.M{"created_at": -1})

	cursor, err := r.col.Find(ctx, bson.M{"status": status}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var shipments []*models.Shipment
	err = cursor.All(ctx, &shipments)
	if err != nil {
		return nil, err
	}

	return shipments, nil
}

// mapShipmentFromBSON maps a BSON document to models.Shipment
func mapShipmentFromBSON(m bson.M) (*models.Shipment, error) {
	var s models.Shipment
	// id
	if v, ok := m["id"].(string); ok {
		id, err := uuid.Parse(v)
		if err != nil {
			return nil, fmt.Errorf("invalid id: %w", err)
		}
		s.ID = id
	}
	if v, ok := m["tracking_number"].(string); ok {
		s.TrackingNumber = v
	}
	if v, ok := m["sender_name"].(string); ok {
		s.SenderName = v
	}
	if v, ok := m["sender_address"].(string); ok {
		s.SenderAddress = v
	}
	if v, ok := m["recipient_name"].(string); ok {
		s.RecipientName = v
	}
	if v, ok := m["recipient_address"].(string); ok {
		s.RecipientAddress = v
	}
	if v, ok := m["status"].(string); ok {
		s.Status = v
	}
	if v, ok := m["created_by_admin_id"].(string); ok {
		uid, err := uuid.Parse(v)
		if err == nil {
			s.CreatedByAdminID = uid
		}
	}
	if v, ok := m["created_at"].(time.Time); ok {
		s.CreatedAt = v
	} else if dt, ok := m["created_at"].(primitive.DateTime); ok {
		s.CreatedAt = dt.Time()
	}
	if v, ok := m["updated_at"].(time.Time); ok {
		s.UpdatedAt = v
	} else if dt, ok := m["updated_at"].(primitive.DateTime); ok {
		s.UpdatedAt = dt.Time()
	}
	if v, ok := m["expected_delivery_date"].(time.Time); ok {
		s.ExpectedDeliveryDate = &v
	} else if dt, ok := m["expected_delivery_date"].(primitive.DateTime); ok {
		t := dt.Time()
		s.ExpectedDeliveryDate = &t
	}
	if v, ok := m["weight_kg"].(float64); ok {
		s.WeightKg = &v
	}
	if v, ok := m["contents"].(string); ok {
		s.Contents = &v
	}
	if v, ok := m["recipient_email"].(string); ok {
		s.RecipientEmail = v
	}
	if v, ok := m["notify_on_status_change"].(bool); ok {
		s.NotifyOnStatusChange = v
	}
	if v, ok := m["last_email_sent_at"].(time.Time); ok {
		s.LastEmailSentAt = &v
	} else if dt, ok := m["last_email_sent_at"].(primitive.DateTime); ok {
		t := dt.Time()
		s.LastEmailSentAt = &t
	}
	if v, ok := m["last_email_status"].(string); ok {
		s.LastEmailStatus = &v
	}
	return &s, nil
}
