package services

import (
	"reservetransit-backend/internal/models"
	"reservetransit-backend/internal/repositories"
	"reservetransit-backend/internal/utils"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type FeedbackService struct {
	repo *repositories.FeedbackRepository
}

func NewFeedbackService(repo *repositories.FeedbackRepository) *FeedbackService {
	return &FeedbackService{repo: repo}
}

func (s *FeedbackService) SubmitFeedback(req *models.FeedbackCreateRequest) (*models.Feedback, error) {
	// Honeypot
	if strings.TrimSpace(req.HoneyPot) != "" {
		return nil, utils.NewAppError(400, "Invalid submission", "spam honeypot tripped")
	}
	if !utils.ValidateEmail(req.Email) {
		return nil, utils.NewAppError(400, "Invalid email format", "")
	}
	if req.Rating < 1 || req.Rating > 5 {
		return nil, utils.NewAppError(400, "Rating must be between 1 and 5", "")
	}
	if req.Type != "review" && req.Type != "complaint" {
		return nil, utils.NewAppError(400, "Invalid type", "")
	}
	msg := strings.TrimSpace(req.Message)
	if len(msg) < 5 || len(msg) > 2000 {
		return nil, utils.NewAppError(400, "Message must be 5-2000 characters", "")
	}
	fb := &models.Feedback{
		Name:           strings.TrimSpace(req.Name),
		Email:          strings.ToLower(strings.TrimSpace(req.Email)),
		Phone:          strings.TrimSpace(req.Phone),
		Rating:         req.Rating,
		Type:           req.Type,
		Message:        msg,
		ShipmentNumber: strings.TrimSpace(req.ShipmentNumber),
		Status:         "new",
		IsSpam:         false,
	}
	if err := s.repo.CreateFeedback(fb); err != nil {
		return nil, utils.NewAppError(500, "Failed to save feedback", err.Error())
	}
	return fb, nil
}

type FeedbackListParams struct {
	Status    string
	Type      string
	MinRating int
	Search    string
	Limit     int64
	Offset    int64
}

func (s *FeedbackService) ListFeedback(params FeedbackListParams) ([]*models.Feedback, error) {
	filter := repositories.FeedbackListFilter{Status: params.Status, Type: params.Type, MinRating: params.MinRating, Search: params.Search}
	return s.repo.List(filter, params.Limit, params.Offset)
}

func (s *FeedbackService) GetByIDHex(idHex string) (*models.Feedback, error) {
	if !primitive.IsValidObjectID(idHex) {
		return nil, utils.NewAppError(400, "Invalid ID", "")
	}
	oid, _ := primitive.ObjectIDFromHex(idHex)
	fb, err := s.repo.GetByID(oid)
	if err != nil {
		return nil, utils.NewAppError(500, "Failed to load feedback", err.Error())
	}
	if fb == nil {
		return nil, utils.NewAppError(404, "Feedback not found", "")
	}
	return fb, nil
}

func (s *FeedbackService) UpdateStatus(idHex, status, notes string) error {
	if status != "new" && status != "in_review" && status != "resolved" {
		return utils.NewAppError(400, "Invalid status", "")
	}
	if !primitive.IsValidObjectID(idHex) {
		return utils.NewAppError(400, "Invalid ID", "")
	}
	oid, _ := primitive.ObjectIDFromHex(idHex)
	updates := bson.M{"status": status}
	if strings.TrimSpace(notes) != "" {
		updates["notes"] = strings.TrimSpace(notes)
	}
	if err := s.repo.Update(oid, updates); err != nil {
		return utils.NewAppError(500, "Failed to update status", err.Error())
	}
	return nil
}
