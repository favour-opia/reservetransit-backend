package repositories

import (
	"context"
	"errors"
	"reservetransit-backend/internal/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type FeedbackRepository struct {
	col *mongo.Collection
}

func NewFeedbackRepository(col *mongo.Collection) *FeedbackRepository {
	return &FeedbackRepository{col: col}
}

func (r *FeedbackRepository) CreateFeedback(f *models.Feedback) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	now := time.Now().UTC()
	f.CreatedAt = now
	f.UpdatedAt = now
	f.Status = "new"
	_, err := r.col.InsertOne(ctx, f)
	return err
}

func (r *FeedbackRepository) GetByID(id primitive.ObjectID) (*models.Feedback, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var fb models.Feedback
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&fb)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &fb, nil
}

type FeedbackListFilter struct {
	Status    string
	Type      string
	MinRating int
	Search    string
}

func (r *FeedbackRepository) List(filter FeedbackListFilter, limit, offset int64) ([]*models.Feedback, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	q := bson.M{}
	if filter.Status != "" {
		q["status"] = filter.Status
	}
	if filter.Type != "" {
		q["type"] = filter.Type
	}
	if filter.MinRating > 0 {
		q["rating"] = bson.M{"$gte": filter.MinRating}
	}
	if filter.Search != "" {
		q["$or"] = []bson.M{
			{"name": bson.M{"$regex": filter.Search, "$options": "i"}},
			{"email": bson.M{"$regex": filter.Search, "$options": "i"}},
			{"message": bson.M{"$regex": filter.Search, "$options": "i"}},
		}
	}
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(limit).SetSkip(offset)
	cur, err := r.col.Find(ctx, q, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []*models.Feedback
	for cur.Next(ctx) {
		var f models.Feedback
		if err := cur.Decode(&f); err != nil {
			return nil, err
		}
		out = append(out, &f)
	}
	return out, cur.Err()
}

func (r *FeedbackRepository) Update(id primitive.ObjectID, updates bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	updates["updated_at"] = time.Now().UTC()
	res, err := r.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("not found")
	}
	return nil
}
