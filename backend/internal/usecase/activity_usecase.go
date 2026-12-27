package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
)

type ActivityUseCase struct {
	repo   domain.ActivityRepository
	cache  domain.CachePort
	logger *slog.Logger
}

func NewActivityUseCase(repo domain.ActivityRepository, cache domain.CachePort, logger *slog.Logger) *ActivityUseCase {
	return &ActivityUseCase{
		repo:   repo,
		cache:  cache,
		logger: logger,
	}
}

type ActivityInput struct {
	Type       domain.ActivityType
	EntityType domain.EntityType
	EntityID   uuid.UUID
	Title      string
	Body       string
}

func (uc *ActivityUseCase) Create(ctx context.Context, actorID uuid.UUID, in ActivityInput) (*domain.Activity, error) {
	if !in.Type.IsValid() || in.Type == domain.ActivitySystem {
		return nil, fmt.Errorf("%w: type must be note, call, email, or meeting", domain.ErrInvalidInput)
	}
	if !in.EntityType.IsValid() {
		return nil, fmt.Errorf("%w: invalid entity_type", domain.ErrInvalidInput)
	}
	if in.EntityID == uuid.Nil {
		return nil, fmt.Errorf("%w: entity_id is required", domain.ErrInvalidInput)
	}

	title := strings.TrimSpace(in.Title)
	body := strings.TrimSpace(in.Body)
	if title == "" && body == "" {
		return nil, fmt.Errorf("%w: title or body is required", domain.ErrInvalidInput)
	}
	if title == "" {
		title = defaultActivityTitle(in.Type)
	}

	activity := &domain.Activity{
		ID:         uuid.New(),
		Type:       in.Type,
		EntityType: in.EntityType,
		EntityID:   in.EntityID,
		Title:      title,
		Body:       body,
		AuthorID:   actorID,
		CreatedAt:  time.Now().UTC(),
	}

	if err := uc.repo.Create(ctx, activity); err != nil {
		return nil, err
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return activity, nil
}

func (uc *ActivityUseCase) List(ctx context.Context, filter domain.ActivityFilter) (domain.PageResult[domain.Activity], error) {
	filter.Normalize()
	return uc.repo.List(ctx, filter)
}

func defaultActivityTitle(t domain.ActivityType) string {
	switch t {
	case domain.ActivityCall:
		return "Звонок"
	case domain.ActivityEmail:
		return "Письмо"
	case domain.ActivityMeeting:
		return "Встреча"
	default:
		return "Заметка"
	}
}
