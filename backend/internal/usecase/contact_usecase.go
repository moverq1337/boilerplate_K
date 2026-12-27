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

type ContactUseCase struct {
	repo        domain.ContactRepository
	companies   domain.CompanyRepository
	activities  domain.ActivityRepository
	cache       domain.CachePort
	publisher   domain.EventPublisher
	eventsTopic string
	logger      *slog.Logger
}

func NewContactUseCase(
	repo domain.ContactRepository,
	companies domain.CompanyRepository,
	activities domain.ActivityRepository,
	cache domain.CachePort,
	publisher domain.EventPublisher,
	eventsTopic string,
	logger *slog.Logger,
) *ContactUseCase {
	return &ContactUseCase{
		repo:        repo,
		companies:   companies,
		activities:  activities,
		cache:       cache,
		publisher:   publisher,
		eventsTopic: eventsTopic,
		logger:      logger,
	}
}

type ContactInput struct {
	FirstName string
	LastName  string
	Email     string
	Phone     string
	Position  string
	CompanyID *uuid.UUID
	OwnerID   *uuid.UUID
	Notes     string
}

func (uc *ContactUseCase) Create(ctx context.Context, actorID uuid.UUID, in ContactInput) (*domain.Contact, error) {
	firstName := strings.TrimSpace(in.FirstName)
	if firstName == "" {
		return nil, fmt.Errorf("%w: first_name is required", domain.ErrInvalidInput)
	}

	if in.CompanyID != nil && uc.companies != nil {
		if _, err := uc.companies.GetByID(ctx, *in.CompanyID); err != nil {
			return nil, fmt.Errorf("%w: company not found", domain.ErrInvalidInput)
		}
	}

	ownerID := actorID
	if in.OwnerID != nil {
		ownerID = *in.OwnerID
	}

	now := time.Now().UTC()
	contact := &domain.Contact{
		ID:        uuid.New(),
		FirstName: firstName,
		LastName:  strings.TrimSpace(in.LastName),
		Email:     strings.ToLower(strings.TrimSpace(in.Email)),
		Phone:     strings.TrimSpace(in.Phone),
		Position:  strings.TrimSpace(in.Position),
		CompanyID: in.CompanyID,
		OwnerID:   ownerID,
		Notes:     strings.TrimSpace(in.Notes),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := uc.repo.Create(ctx, contact); err != nil {
		return nil, err
	}

	if uc.activities != nil {
		_ = uc.activities.Create(ctx, &domain.Activity{
			ID:         uuid.New(),
			Type:       domain.ActivitySystem,
			EntityType: domain.EntityContact,
			EntityID:   contact.ID,
			Title:      "Контакт создан",
			Body:       fmt.Sprintf("Добавлен контакт %s", contact.FullName()),
			AuthorID:   actorID,
			CreatedAt:  now,
		})
	}

	if uc.publisher != nil {
		evt := domain.NewDomainEvent(domain.EventContactCreated, string(domain.EntityContact), contact.ID, actorID, map[string]any{
			"name":       contact.FullName(),
			"company_id": contact.CompanyID,
		})
		if err := uc.publisher.Publish(ctx, uc.eventsTopic, evt); err != nil && uc.logger != nil {
			uc.logger.Warn("failed to publish contact.created event", "error", err)
		}
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, contact.ID)
}

func (uc *ContactUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Contact, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *ContactUseCase) List(ctx context.Context, filter domain.ContactFilter) (domain.PageResult[domain.Contact], error) {
	filter.Normalize()
	return uc.repo.List(ctx, filter)
}

func (uc *ContactUseCase) Update(ctx context.Context, id uuid.UUID, in ContactInput) (*domain.Contact, error) {
	contact, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	firstName := strings.TrimSpace(in.FirstName)
	if firstName == "" {
		return nil, fmt.Errorf("%w: first_name is required", domain.ErrInvalidInput)
	}

	if in.CompanyID != nil && uc.companies != nil {
		if _, err := uc.companies.GetByID(ctx, *in.CompanyID); err != nil {
			return nil, fmt.Errorf("%w: company not found", domain.ErrInvalidInput)
		}
	}

	contact.FirstName = firstName
	contact.LastName = strings.TrimSpace(in.LastName)
	contact.Email = strings.ToLower(strings.TrimSpace(in.Email))
	contact.Phone = strings.TrimSpace(in.Phone)
	contact.Position = strings.TrimSpace(in.Position)
	contact.CompanyID = in.CompanyID
	contact.Notes = strings.TrimSpace(in.Notes)
	if in.OwnerID != nil {
		contact.OwnerID = *in.OwnerID
	}
	contact.UpdatedAt = time.Now().UTC()

	if err := uc.repo.Update(ctx, contact); err != nil {
		return nil, err
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, contact.ID)
}

func (uc *ContactUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := uc.repo.Delete(ctx, id); err != nil {
		return err
	}
	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return nil
}
