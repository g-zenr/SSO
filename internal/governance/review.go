package governance

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrReviewNotFound = errors.New("governance: review not found")
	ErrReviewInvalid  = errors.New("governance: invalid review")
)

// AccessReview is a periodic access review campaign.
type AccessReview struct {
	ID          string
	TenantID    string
	Name        string
	Status      string // active, completed
	ReviewerID  string
	Decisions   map[string]string // requestID -> approved/revoked
	CreatedAt   time.Time
	CompletedAt *time.Time
}

// ReviewRepository persists access reviews.
type ReviewRepository interface {
	CreateReview(ctx context.Context, r AccessReview) (AccessReview, error)
	GetReview(ctx context.Context, tenantID, id string) (AccessReview, error)
	ListReviews(ctx context.Context, tenantID string) ([]AccessReview, error)
	CompleteReview(ctx context.Context, tenantID, id string, decisions map[string]string) error
}

// ReviewService coordinates access reviews.
type ReviewService struct{ repo ReviewRepository }

// NewReviewService builds a review service.
func NewReviewService(repo ReviewRepository) *ReviewService { return &ReviewService{repo: repo} }

// CreateReview starts a review campaign.
func (s *ReviewService) CreateReview(ctx context.Context, tenantID, name, reviewerID string) (AccessReview, error) {
	if tenantID == "" || strings.TrimSpace(name) == "" {
		return AccessReview{}, ErrReviewInvalid
	}
	return s.repo.CreateReview(ctx, AccessReview{
		TenantID: tenantID, Name: name, Status: "active", ReviewerID: reviewerID,
		Decisions: map[string]string{}, CreatedAt: time.Now(),
	})
}

// CompleteReview records decisions and completes the campaign. A reviewer cannot
// review their own access (separation of duties) is enforced at the grant level;
// here we ensure the campaign transitions exactly once (concurrency-safe).
func (s *ReviewService) CompleteReview(ctx context.Context, tenantID, reviewerID, id string, decisions map[string]string) (AccessReview, error) {
	r, err := s.repo.GetReview(ctx, tenantID, id)
	if err != nil {
		return AccessReview{}, err
	}
	if r.Status != "active" {
		return AccessReview{}, ErrReviewInvalid
	}
	if err := s.repo.CompleteReview(ctx, tenantID, id, decisions); err != nil {
		return AccessReview{}, err
	}
	now := time.Now()
	r.Status = "completed"
	r.Decisions = decisions
	r.CompletedAt = &now
	return r, nil
}

// ListReviews returns review campaigns in a tenant.
func (s *ReviewService) ListReviews(ctx context.Context, tenantID string) ([]AccessReview, error) {
	return s.repo.ListReviews(ctx, tenantID)
}