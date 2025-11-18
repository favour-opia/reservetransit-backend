package services

import (
	"errors"
	"reservetransit-backend/internal/models"
	"reservetransit-backend/internal/repositories"
	"reservetransit-backend/internal/utils"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles authentication logic
type AuthService struct {
	userRepo  *repositories.UserRepository
	jwtSecret string
	jwtExpiry time.Duration
}

// CreateAdmin creates an admin or super_admin
func (s *AuthService) CreateAdmin(email, password, fullName, role string) (*models.User, error) {
	if role != "admin" && role != "super_admin" {
		return nil, utils.NewAppError(400, "Invalid role", "")
	}
	if !utils.ValidateEmail(email) {
		return nil, utils.NewAppError(400, "Invalid email format", "")
	}
	if !utils.ValidatePassword(password) {
		return nil, utils.NewAppError(400, "Password must be at least 8 characters", "")
	}
	hash, err := s.HashPassword(password)
	if err != nil {
		return nil, utils.NewAppError(500, "Failed to hash password", err.Error())
	}
	user := &models.User{Email: email, PasswordHash: hash, FullName: fullName, Role: role, IsActive: true}
	if err := s.userRepo.CreateUser(user); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return nil, appErr
		}
		return nil, utils.NewAppError(500, "Failed to create user", err.Error())
	}
	user.PasswordHash = ""
	return user, nil
}

// ListUsers returns users with pagination
func (s *AuthService) ListUsers(limit, offset int64) ([]*models.User, error) {
	return s.userRepo.ListUsers(limit, offset)
}

// UpdateUserRole updates a user's role
func (s *AuthService) UpdateUserRole(userIDHex, role string) error {
	if role != "admin" && role != "super_admin" {
		return utils.NewAppError(400, "Invalid role", "")
	}
	if !primitive.IsValidObjectID(userIDHex) {
		return utils.NewAppError(400, "Invalid user ID", "")
	}
	oid, _ := primitive.ObjectIDFromHex(userIDHex)
	// Load target user
	user, err := s.userRepo.GetUserByID(oid)
	if err != nil || user == nil {
		return utils.NewAppError(404, "User not found", "")
	}
	// Prevent demoting the last remaining super_admin
	if user.Role == "super_admin" && role != "super_admin" {
		count, err := s.userRepo.CountSuperAdmins()
		if err != nil {
			return utils.NewAppError(500, "Failed to verify super admin count", err.Error())
		}
		if count <= 1 {
			return utils.NewAppError(400, "Cannot demote the last super_admin", "")
		}
	}
	return s.userRepo.UpdateUserRole(oid, role)
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo *repositories.UserRepository, jwtSecret string, jwtExpiryHours int) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpiry: time.Duration(jwtExpiryHours) * time.Hour,
	}
}

// Login authenticates user and returns JWT token
func (s *AuthService) Login(email, password string) (*models.UserLoginResponse, error) {
	// Validate input
	if email == "" || password == "" {
		return nil, utils.NewAppError(400, "Email and password are required", "")
	}

	// Get user from database
	user, err := s.userRepo.GetUserByEmail(email)
	if err != nil || user == nil {
		return nil, utils.NewAppError(401, "Invalid email or password", "")
	}

	// Verify password
	if !s.VerifyPassword(user.PasswordHash, password) {
		return nil, utils.NewAppError(401, "Invalid email or password", "")
	}

	// Generate JWT token
	token, err := s.GenerateJWT(user.ID)
	if err != nil {
		return nil, utils.NewAppError(500, "Failed to generate token", err.Error())
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return &models.UserLoginResponse{
		AccessToken:  token,
		RefreshToken: token, // In production, use separate refresh token
		User:         *user,
	}, nil
}

// Register creates a new admin user
func (s *AuthService) Register(email, password, fullName string) (*models.User, error) {
	// Validate input
	if !utils.ValidateEmail(email) {
		return nil, utils.NewAppError(400, "Invalid email format", "")
	}

	if !utils.ValidatePassword(password) {
		return nil, utils.NewAppError(400, "Password must be at least 8 characters", "")
	}

	// Hash password
	hashedPassword, err := s.HashPassword(password)
	if err != nil {
		return nil, utils.NewAppError(500, "Failed to hash password", err.Error())
	}

	// Create user
	user := &models.User{
		Email:        email,
		PasswordHash: hashedPassword,
		FullName:     fullName,
		Role:         "admin",
		IsActive:     true,
	}

	if err := s.userRepo.CreateUser(user); err != nil {
		if appErr, ok := err.(*utils.AppError); ok {
			return nil, appErr
		}
		return nil, utils.NewAppError(500, "Failed to create user", err.Error())
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

// GenerateJWT generates a JWT token
func (s *AuthService) GenerateJWT(userID interface{}) (string, error) {
	var sub interface{} = userID
	if id, ok := userID.(primitive.ObjectID); ok {
		sub = id.Hex()
	}
	claims := jwt.MapClaims{
		"sub": sub,
		"exp": time.Now().Add(s.jwtExpiry).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// ValidateJWT validates a JWT token and returns user ID
func (s *AuthService) ValidateJWT(tokenString string) (interface{}, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, utils.NewAppError(401, "Invalid token", "")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, utils.NewAppError(401, "Invalid token claims", "")
	}

	return claims["sub"], nil
}

// HashPassword hashes a password
func (s *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// VerifyPassword verifies a password against its hash
func (s *AuthService) VerifyPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GetUserByID returns active user by hex ID
func (s *AuthService) GetUserByID(idHex string) (*models.User, error) {
	if !primitive.IsValidObjectID(idHex) {
		return nil, utils.NewAppError(400, "Invalid user ID", "")
	}
	oid, _ := primitive.ObjectIDFromHex(idHex)
	return s.userRepo.GetUserByID(oid)
}

// ChangePassword allows a user to change their own password
func (s *AuthService) ChangePassword(userIDHex, oldPassword, newPassword string) error {
	if !primitive.IsValidObjectID(userIDHex) {
		return utils.NewAppError(400, "Invalid user ID", "")
	}
	if !utils.ValidatePassword(newPassword) {
		return utils.NewAppError(400, "Password must be at least 8 characters", "")
	}
	oid, _ := primitive.ObjectIDFromHex(userIDHex)
	user, err := s.userRepo.GetUserByID(oid)
	if err != nil || user == nil {
		return utils.NewAppError(404, "User not found", "")
	}
	if !s.VerifyPassword(user.PasswordHash, oldPassword) {
		return utils.NewAppError(401, "Old password is incorrect", "")
	}
	hash, err := s.HashPassword(newPassword)
	if err != nil {
		return utils.NewAppError(500, "Failed to hash password", err.Error())
	}
	return s.userRepo.UpdatePasswordHash(oid, hash)
}

// SetPasswordForUser allows privileged caller to set password for another user
func (s *AuthService) SetPasswordForUser(userIDHex, newPassword string) error {
	if !primitive.IsValidObjectID(userIDHex) {
		return utils.NewAppError(400, "Invalid user ID", "")
	}
	if !utils.ValidatePassword(newPassword) {
		return utils.NewAppError(400, "Password must be at least 8 characters", "")
	}
	oid, _ := primitive.ObjectIDFromHex(userIDHex)
	_, err := s.userRepo.GetUserByID(oid)
	if err != nil {
		return utils.NewAppError(404, "User not found", "")
	}
	hash, err := s.HashPassword(newPassword)
	if err != nil {
		return utils.NewAppError(500, "Failed to hash password", err.Error())
	}
	return s.userRepo.UpdatePasswordHash(oid, hash)
}
