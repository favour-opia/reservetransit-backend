package repositories

import (
	"context"
	"errors"
	"reservetransit-backend/internal/models"
	"reservetransit-backend/internal/utils"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// UserRepository handles user database operations
type UserRepository struct {
	col *mongo.Collection
}

// NewUserRepository creates a new user repository
func NewUserRepository(col *mongo.Collection) *UserRepository {
	return &UserRepository{col: col}
}

// CreateUser creates a new admin user
func (r *UserRepository) CreateUser(user *models.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	now := time.Now().UTC()
	if user.ID.IsZero() {
		user.ID = primitive.NewObjectID()
	}
	user.CreatedAt = now
	user.UpdatedAt = now
	if user.Role == "" {
		user.Role = "admin"
	}
	if !user.IsActive {
		user.IsActive = true
	}

	// Unique index on email should enforce uniqueness; still check duplicate error code
	_, err := r.col.InsertOne(ctx, user)
	if err != nil {
		var we *mongo.WriteException
		if errors.As(err, &we) {
			for _, e := range we.WriteErrors {
				if e.Code == 11000 { // duplicate key
					return utils.NewAppError(409, "Email already exists", "")
				}
			}
		}
		return err
	}
	return nil
}

// GetUserByEmail retrieves user by email
func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var user models.User
	err := r.col.FindOne(ctx, bson.M{"email": email, "is_active": true}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID retrieves user by ID
func (r *UserRepository) GetUserByID(id primitive.ObjectID) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var user models.User
	err := r.col.FindOne(ctx, bson.M{"_id": id, "is_active": true}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser updates user information
func (r *UserRepository) UpdateUser(userID primitive.ObjectID, updates map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	updates["updated_at"] = time.Now().UTC()

	_, err := r.col.UpdateOne(
		ctx,
		bson.M{"_id": userID},
		bson.M{"$set": updates},
	)
	return err
}

// ListUsers returns active users with pagination
func (r *UserRepository) ListUsers(limit, offset int64) ([]*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"is_active": true}
	opts := options.Find()
	opts.SetLimit(limit)
	opts.SetSkip(offset)

	cur, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var users []*models.User
	for cur.Next(ctx) {
		var u models.User
		if err := cur.Decode(&u); err != nil {
			return nil, err
		}
		u.PasswordHash = ""
		users = append(users, &u)
	}
	return users, cur.Err()
}

// UpdateUserRole updates the role of a user
func (r *UserRepository) UpdateUserRole(userID primitive.ObjectID, role string) error {
	return r.UpdateUser(userID, map[string]interface{}{"role": role})
}

// UpdatePasswordHash updates the password hash of a user
func (r *UserRepository) UpdatePasswordHash(userID primitive.ObjectID, hash string) error {
	return r.UpdateUser(userID, map[string]interface{}{"password_hash": hash})
}

// CountSuperAdmins returns the count of active super_admins
func (r *UserRepository) CountSuperAdmins() (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return r.col.CountDocuments(ctx, bson.M{"role": "super_admin", "is_active": true})
}
