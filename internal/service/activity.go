package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jaypyles/activity-monitor/internal/models"
	"gorm.io/gorm"
)

// ActivityService implements persistence for activities.
type ActivityService struct {
	db *gorm.DB
}

// NewActivityService constructs an ActivityService backed by db.
func NewActivityService(db *gorm.DB) *ActivityService {
	return &ActivityService{db: db}
}

// CreateInput is the payload for creating an activity.
type CreateInput struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Kind        string    `json:"kind"`
	StartedAt   time.Time `json:"started_at"`
}

// List returns up to limit activities ordered by most recent start time.
func (s *ActivityService) List(ctx context.Context, limit int) ([]models.Activity, error) {
	var rows []models.Activity
	q := s.db.WithContext(ctx).Order("started_at desc")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list activities: %w", err)
	}
	return rows, nil
}

// Get returns one activity by ID, or ErrNotFound.
func (s *ActivityService) Get(ctx context.Context, id uint) (models.Activity, error) {
	var row models.Activity
	err := s.db.WithContext(ctx).First(&row, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Activity{}, ErrNotFound
	}
	if err != nil {
		return models.Activity{}, fmt.Errorf("get activity %d: %w", id, err)
	}
	return row, nil
}

// Create stores a new activity after applying defaults.
func (s *ActivityService) Create(ctx context.Context, in CreateInput) (models.Activity, error) {
	if in.Title == "" {
		return models.Activity{}, ErrInvalidInput
	}
	kind := in.Kind
	if kind == "" {
		kind = "general"
	}
	started := in.StartedAt
	if started.IsZero() {
		started = time.Now().UTC()
	}
	row := models.Activity{
		Title:       in.Title,
		Description: in.Description,
		Kind:        kind,
		StartedAt:   started.UTC(),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return models.Activity{}, fmt.Errorf("create activity: %w", err)
	}
	return row, nil
}

// Delete removes an activity by ID, or ErrNotFound.
func (s *ActivityService) Delete(ctx context.Context, id uint) error {
	res := s.db.WithContext(ctx).Delete(&models.Activity{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete activity %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// ErrNotFound indicates the requested activity does not exist.
var ErrNotFound = errors.New("activity not found")

// ErrInvalidInput indicates caller-supplied fields failed validation.
var ErrInvalidInput = errors.New("invalid input")