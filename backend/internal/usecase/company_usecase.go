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

type CompanyUseCase struct {
	repo        domain.CompanyRepository
	activities  domain.ActivityRepository
	cache       domain.CachePort
	publisher   domain.EventPublisher
	eventsTopic string
	logger      *slog.Logger
}

func NewCompanyUseCase(
	repo domain.CompanyRepository,
	activities domain.ActivityRepository,
	cache domain.CachePort,
	publisher domain.EventPublisher,
	eventsTopic string,
	logger *slog.Logger,
) *CompanyUseCase {
	return &CompanyUseCase{
		repo:        repo,
		activities:  activities,
		cache:       cache,
		publisher:   publisher,
		eventsTopic: eventsTopic,
		logger:      logger,
	}
}

type CompanyInput struct {
	Name     string
	Industry string
	Website  string
	Phone    string
	Address  string
	Notes    string
	OwnerID  *uuid.UUID
}

func (uc *CompanyUseCase) Create(ctx context.Context, actorID uuid.UUID, in CompanyInput) (*domain.Company, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: company name is required", domain.ErrInvalidInput)
	}

	ownerID := actorID
	if in.OwnerID != nil {
		ownerID = *in.OwnerID
	}

	now := time.Now().UTC()
	company := &domain.Company{
		ID:        uuid.New(),
		Name:      name,
		Industry:  strings.TrimSpace(in.Industry),
		Website:   strings.TrimSpace(in.Website),
		Phone:     strings.TrimSpace(in.Phone),
		Address:   strings.TrimSpace(in.Address),
		Notes:     strings.TrimSpace(in.Notes),
		OwnerID:   ownerID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := uc.repo.Create(ctx, company); err != nil {
		return nil, err
	}

	if uc.activities != nil {
		_ = uc.activities.Create(ctx, &domain.Activity{
			ID:         uuid.New(),
			Type:       domain.ActivitySystem,
			EntityType: domain.EntityCompany,
			EntityID:   company.ID,
			Title:      "Компания создана",
			Body:       fmt.Sprintf("Добавлена компания \"%s\"", company.Name),
			AuthorID:   actorID,
			CreatedAt:  now,
		})
	}

	if uc.publisher != nil {
		evt := domain.NewDomainEvent(domain.EventCompanyCreated, string(domain.EntityCompany), company.ID, actorID, map[string]any{
			"name":     company.Name,
			"industry": company.Industry,
		})
		if err := uc.publisher.Publish(ctx, uc.eventsTopic, evt); err != nil && uc.logger != nil {
			uc.logger.Warn("failed to publish company.created event", "error", err)
		}
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, company.ID)
}

func (uc *CompanyUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *CompanyUseCase) List(ctx context.Context, filter domain.CompanyFilter) (domain.PageResult[domain.Company], error) {
	filter.Normalize()
	return uc.repo.List(ctx, filter)
}

func (uc *CompanyUseCase) Update(ctx context.Context, id uuid.UUID, in CompanyInput) (*domain.Company, error) {
	company, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: company name is required", domain.ErrInvalidInput)
	}

	company.Name = name
	company.Industry = strings.TrimSpace(in.Industry)
	company.Website = strings.TrimSpace(in.Website)
	company.Phone = strings.TrimSpace(in.Phone)
	company.Address = strings.TrimSpace(in.Address)
	company.Notes = strings.TrimSpace(in.Notes)
	if in.OwnerID != nil {
		company.OwnerID = *in.OwnerID
	}
	company.UpdatedAt = time.Now().UTC()

	if err := uc.repo.Update(ctx, company); err != nil {
		return nil, err
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, company.ID)
}

func (uc *CompanyUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := uc.repo.Delete(ctx, id); err != nil {
		return err
	}
	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return nil
}
