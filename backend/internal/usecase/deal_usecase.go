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

type DealUseCase struct {
	repo        domain.DealRepository
	activities  domain.ActivityRepository
	cache       domain.CachePort
	publisher   domain.EventPublisher
	eventsTopic string
	logger      *slog.Logger
}

func NewDealUseCase(
	repo domain.DealRepository,
	activities domain.ActivityRepository,
	cache domain.CachePort,
	publisher domain.EventPublisher,
	eventsTopic string,
	logger *slog.Logger,
) *DealUseCase {
	return &DealUseCase{
		repo:        repo,
		activities:  activities,
		cache:       cache,
		publisher:   publisher,
		eventsTopic: eventsTopic,
		logger:      logger,
	}
}

type DealInput struct {
	Title             string
	Amount            float64
	Currency          string
	StageID           *uuid.UUID
	Probability       *int
	ExpectedCloseDate *time.Time
	CompanyID         *uuid.UUID
	ContactID         *uuid.UUID
	OwnerID           *uuid.UUID
	Description       string
}

func (uc *DealUseCase) ListStages(ctx context.Context) ([]domain.PipelineStage, error) {
	return uc.repo.ListStages(ctx)
}

func (uc *DealUseCase) Create(ctx context.Context, actorID uuid.UUID, in DealInput) (*domain.Deal, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: deal title is required", domain.ErrInvalidInput)
	}
	if in.Amount < 0 {
		return nil, fmt.Errorf("%w: deal amount cannot be negative", domain.ErrInvalidInput)
	}

	stage, err := uc.resolveStage(ctx, in.StageID)
	if err != nil {
		return nil, err
	}

	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = "USD"
	}

	probability := stage.Probability
	if in.Probability != nil {
		if *in.Probability < 0 || *in.Probability > 100 {
			return nil, fmt.Errorf("%w: probability must be between 0 and 100", domain.ErrInvalidInput)
		}
		probability = *in.Probability
	}

	ownerID := actorID
	if in.OwnerID != nil {
		ownerID = *in.OwnerID
	}

	now := time.Now().UTC()
	deal := &domain.Deal{
		ID:                uuid.New(),
		Title:             title,
		Amount:            in.Amount,
		Currency:          currency,
		StageID:           stage.ID,
		Status:            statusFromStage(stage),
		Probability:       probability,
		ExpectedCloseDate: in.ExpectedCloseDate,
		CompanyID:         in.CompanyID,
		ContactID:         in.ContactID,
		OwnerID:           ownerID,
		Position:          0,
		Description:       strings.TrimSpace(in.Description),
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := uc.repo.Create(ctx, deal); err != nil {
		return nil, err
	}

	if uc.activities != nil {
		_ = uc.activities.Create(ctx, &domain.Activity{
			ID:         uuid.New(),
			Type:       domain.ActivitySystem,
			EntityType: domain.EntityDeal,
			EntityID:   deal.ID,
			Title:      "Сделка создана",
			Body:       fmt.Sprintf("Создана сделка \"%s\" на этапе \"%s\"", deal.Title, stage.Name),
			AuthorID:   actorID,
			CreatedAt:  now,
		})
	}

	if uc.publisher != nil {
		evt := domain.NewDomainEvent(domain.EventDealCreated, string(domain.EntityDeal), deal.ID, actorID, map[string]any{
			"title":    deal.Title,
			"amount":   deal.Amount,
			"currency": deal.Currency,
			"stage":    stage.Slug,
		})
		if err := uc.publisher.Publish(ctx, uc.eventsTopic, evt); err != nil && uc.logger != nil {
			uc.logger.Warn("failed to publish deal.created event", "error", err)
		}
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, deal.ID)
}

func (uc *DealUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Deal, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *DealUseCase) List(ctx context.Context, filter domain.DealFilter) (domain.PageResult[domain.Deal], error) {
	filter.Normalize()
	return uc.repo.List(ctx, filter)
}

func (uc *DealUseCase) Update(ctx context.Context, actorID, id uuid.UUID, in DealInput) (*domain.Deal, error) {
	deal, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: deal title is required", domain.ErrInvalidInput)
	}
	if in.Amount < 0 {
		return nil, fmt.Errorf("%w: deal amount cannot be negative", domain.ErrInvalidInput)
	}

	prevStageID := deal.StageID
	prevStageName := ""
	if deal.Stage != nil {
		prevStageName = deal.Stage.Name
	}

	var newStage *domain.PipelineStage
	if in.StageID != nil && *in.StageID != deal.StageID {
		newStage, err = uc.repo.GetStageByID(ctx, *in.StageID)
		if err != nil {
			return nil, fmt.Errorf("%w: target stage not found", domain.ErrInvalidInput)
		}
		deal.StageID = newStage.ID
		deal.Status = statusFromStage(newStage)
		deal.Probability = newStage.Probability
	}

	if in.Probability != nil {
		if *in.Probability < 0 || *in.Probability > 100 {
			return nil, fmt.Errorf("%w: probability must be between 0 and 100", domain.ErrInvalidInput)
		}
		deal.Probability = *in.Probability
	}

	deal.Title = title
	deal.Amount = in.Amount
	if strings.TrimSpace(in.Currency) != "" {
		deal.Currency = strings.ToUpper(strings.TrimSpace(in.Currency))
	}
	deal.ExpectedCloseDate = in.ExpectedCloseDate
	deal.CompanyID = in.CompanyID
	deal.ContactID = in.ContactID
	if in.OwnerID != nil {
		deal.OwnerID = *in.OwnerID
	}
	deal.Description = strings.TrimSpace(in.Description)
	deal.UpdatedAt = time.Now().UTC()

	if err := uc.repo.Update(ctx, deal); err != nil {
		return nil, err
	}

	if newStage != nil && prevStageID != newStage.ID {
		uc.recordStageChange(ctx, actorID, deal, prevStageName, newStage)
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, deal.ID)
}

func (uc *DealUseCase) MoveStage(ctx context.Context, actorID, dealID, targetStageID uuid.UUID, position int) (*domain.Deal, error) {
	deal, err := uc.repo.GetByID(ctx, dealID)
	if err != nil {
		return nil, err
	}

	targetStage, err := uc.repo.GetStageByID(ctx, targetStageID)
	if err != nil {
		return nil, fmt.Errorf("%w: target stage not found", domain.ErrInvalidInput)
	}

	prevStageID := deal.StageID
	prevStageName := ""
	if deal.Stage != nil {
		prevStageName = deal.Stage.Name
	}

	deal.StageID = targetStage.ID
	deal.Status = statusFromStage(targetStage)
	deal.Probability = targetStage.Probability
	deal.Position = position
	deal.UpdatedAt = time.Now().UTC()

	if err := uc.repo.Update(ctx, deal); err != nil {
		return nil, err
	}

	if prevStageID != targetStage.ID {
		uc.recordStageChange(ctx, actorID, deal, prevStageName, targetStage)
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, deal.ID)
}

func (uc *DealUseCase) Delete(ctx context.Context, actorID, id uuid.UUID) error {
	if err := uc.repo.Delete(ctx, id); err != nil {
		return err
	}
	if uc.publisher != nil {
		evt := domain.NewDomainEvent(domain.EventDealDeleted, string(domain.EntityDeal), id, actorID, nil)
		_ = uc.publisher.Publish(ctx, uc.eventsTopic, evt)
	}
	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return nil
}

func (uc *DealUseCase) resolveStage(ctx context.Context, stageID *uuid.UUID) (*domain.PipelineStage, error) {
	if stageID != nil {
		stage, err := uc.repo.GetStageByID(ctx, *stageID)
		if err != nil {
			return nil, fmt.Errorf("%w: stage not found", domain.ErrInvalidInput)
		}
		return stage, nil
	}
	stages, err := uc.repo.ListStages(ctx)
	if err != nil {
		return nil, err
	}
	if len(stages) == 0 {
		return nil, fmt.Errorf("%w: no pipeline stages configured", domain.ErrInvalidInput)
	}
	return &stages[0], nil
}

func (uc *DealUseCase) recordStageChange(ctx context.Context, actorID uuid.UUID, deal *domain.Deal, prevStageName string, targetStage *domain.PipelineStage) {
	if uc.activities != nil {
		body := fmt.Sprintf("Этап изменен на \"%s\"", targetStage.Name)
		if prevStageName != "" {
			body = fmt.Sprintf("Этап изменен: \"%s\" -> \"%s\"", prevStageName, targetStage.Name)
		}
		_ = uc.activities.Create(ctx, &domain.Activity{
			ID:         uuid.New(),
			Type:       domain.ActivitySystem,
			EntityType: domain.EntityDeal,
			EntityID:   deal.ID,
			Title:      "Смена этапа воронки",
			Body:       body,
			AuthorID:   actorID,
			CreatedAt:  time.Now().UTC(),
		})
	}

	if uc.publisher != nil {
		evt := domain.NewDomainEvent(domain.EventDealStageChanged, string(domain.EntityDeal), deal.ID, actorID, map[string]any{
			"title":      deal.Title,
			"from_stage": prevStageName,
			"to_stage":   targetStage.Name,
			"status":     deal.Status,
			"amount":     deal.Amount,
		})
		if err := uc.publisher.Publish(ctx, uc.eventsTopic, evt); err != nil && uc.logger != nil {
			uc.logger.Warn("failed to publish deal.stage_changed event", "error", err)
		}
	}
}

func statusFromStage(stage *domain.PipelineStage) domain.DealStatus {
	if stage.IsWon {
		return domain.DealStatusWon
	}
	if stage.IsLost {
		return domain.DealStatusLost
	}
	return domain.DealStatusOpen
}
