package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var MongoClient *mongo.Client
var MongoDB *mongo.Database

// InitMongoDB initializes MongoDB connection
func InitMongoDB(uri string) error {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Verify connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	MongoClient = client
	dbName := os.Getenv("MONGODB_DB_NAME")
	if dbName == "" {
		dbName = "fedex_db"
	}
	MongoDB = client.Database(dbName)

	log.Println("✓ MongoDB connected successfully")
	return nil
}

// CreateIndexes creates necessary indexes for performance
func CreateIndexes() error {

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Users collection
	usersCollection := MongoDB.Collection("users")
	usersIndexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	_, err := usersCollection.Indexes().CreateOne(ctx, usersIndexModel)
	if err != nil {
		return fmt.Errorf("failed to create users email index: %w", err)
	}

	// Shipments collection
	shipmentsCollection := MongoDB.Collection("shipments")
	shipmentsIndexModels := []mongo.IndexModel{
		{Keys: bson.D{{Key: "tracking_number", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "status", Value: 1}}},
		{Keys: bson.D{{Key: "created_at", Value: -1}}},
	}
	_, err = shipmentsCollection.Indexes().CreateMany(ctx, shipmentsIndexModels)
	if err != nil {
		return fmt.Errorf("failed to create shipments indexes: %w", err)
	}

	// Tracking events collection
	trackingCollection := MongoDB.Collection("tracking_events")
	trackingIndexModels := []mongo.IndexModel{
		{Keys: bson.D{{Key: "shipment_id", Value: 1}}},
		{Keys: bson.D{{Key: "created_at", Value: -1}}},
	}
	_, err = trackingCollection.Indexes().CreateMany(ctx, trackingIndexModels)

	if err != nil {
		return fmt.Errorf("failed to create tracking_events indexes: %w", err)
	}

	// Feedback collection
	feedbackCollection := MongoDB.Collection("feedback")
	feedbackIndexModels := []mongo.IndexModel{
		{Keys: bson.D{{Key: "created_at", Value: -1}}},
		{Keys: bson.D{{Key: "email", Value: 1}}},
		{Keys: bson.D{{Key: "status", Value: 1}}},
		{Keys: bson.D{{Key: "type", Value: 1}}},
	}
	_, err = feedbackCollection.Indexes().CreateMany(ctx, feedbackIndexModels)
	if err != nil {
		return fmt.Errorf("failed to create feedback indexes: %w", err)
	}

	log.Println("✓ MongoDB indexes created successfully")
	return nil
}

// CloseDatabase closes the MongoDB connection
func CloseDatabase() error {
	if MongoClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return MongoClient.Disconnect(ctx)
	}
	return nil
}
