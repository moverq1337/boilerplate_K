package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/google/uuid"
)

type spyCache struct {
	deleted []string
}

func (c *spyCache) GetJSON(_ context.Context, _ string, _ any) (bool, error) { return false, nil }
func (c *spyCache) SetJSON(_ context.Context, _ string, _ any, _ time.Duration) error {
	return nil
}
func (c *spyCache) Delete(_ context.Context, keys ...string) error {
	c.deleted = append(c.deleted, keys...)
	return nil
}

type spyPublisher struct {
	events []struct {
		topic string
		event domain.DomainEvent
	}
}

func (p *spyPublisher) Publish(_ context.Context, topic string, event domain.DomainEvent) error {
	p.events = append(p.events, struct {
		topic string
		event domain.DomainEvent
	}{topic: topic, event: event})
	return nil
}

type spyActivityRepo struct {
	items []domain.Activity
}

func (r *spyActivityRepo) Create(_ context.Context, a *domain.Activity) error {
	r.items = append(r.items, *a)
	return nil
}

func (r *spyActivityRepo) List(_ context.Context, p domain.ActivityFilter) (domain.PageResult[domain.Activity], error) {
	return domain.NewPageResult(r.items, int64(len(r.items)), p.Pagination), nil
}

type memDealRepo struct {
	stages []domain.PipelineStage
	deals  map[uuid.UUID]*domain.Deal
}

func newMemDealRepo() *memDealRepo {
	return &memDealRepo{
		stages: []domain.PipelineStage{
			{ID: uuid.New(), Name: "Новый лид", Slug: "lead", Position: 1, Probability: 10},
			{ID: uuid.New(), Name: "Успешно", Slug: "won", Position: 2, Probability: 100, IsWon: true},
		},
		deals: make(map[uuid.UUID]*domain.Deal),
	}
}

func (r *memDealRepo) ListStages(_ context.Context) ([]domain.PipelineStage, error) {
	return r.stages, nil
}

func (r *memDealRepo) GetStageByID(_ context.Context, id uuid.UUID) (*domain.PipelineStage, error) {
	for _, s := range r.stages {
		if s.ID == id {
			cp := s
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *memDealRepo) Create(_ context.Context, d *domain.Deal) error {
	cp := *d
	r.deals[d.ID] = &cp
	return nil
}

func (r *memDealRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Deal, error) {
	d, ok := r.deals[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *d
	for _, s := range r.stages {
		if s.ID == cp.StageID {
			st := s
			cp.Stage = &st
			break
		}
	}
	return &cp, nil
}

func (r *memDealRepo) List(_ context.Context, filter domain.DealFilter) (domain.PageResult[domain.Deal], error) {
	items := make([]domain.Deal, 0, len(r.deals))
	for _, d := range r.deals {
		items = append(items, *d)
	}
	return domain.NewPageResult(items, int64(len(items)), filter.Pagination), nil
}

func (r *memDealRepo) Update(_ context.Context, d *domain.Deal) error {
	cp := *d
	r.deals[d.ID] = &cp
	return nil
}

func (r *memDealRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(r.deals, id)
	return nil
}

func TestDealUseCase_CreateAndMoveStage(t *testing.T) {
	ctx := context.Background()
	dealRepo := newMemDealRepo()
	activities := &spyActivityRepo{}
	cache := &spyCache{}
	publisher := &spyPublisher{}

	uc := usecase.NewDealUseCase(dealRepo, activities, cache, publisher, "crm.events", nil)
	actorID := uuid.New()

	deal, err := uc.Create(ctx, actorID, usecase.DealInput{
		Title:  "Enterprise Deal",
		Amount: 25000,
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	if deal.Status != domain.DealStatusOpen || deal.Probability != 10 {
		t.Fatalf("unexpected initial deal status=%s prob=%d", deal.Status, deal.Probability)
	}
	if len(activities.items) != 1 {
		t.Fatalf("expected 1 activity on create, got %d", len(activities.items))
	}
	if len(publisher.events) != 1 || publisher.events[0].event.Type != domain.EventDealCreated {
		t.Fatalf("expected deal.created event published")
	}

	wonStage := dealRepo.stages[1]
	moved, err := uc.MoveStage(ctx, actorID, deal.ID, wonStage.ID, 0)
	if err != nil {
		t.Fatalf("unexpected move stage error: %v", err)
	}
	if moved.Status != domain.DealStatusWon || moved.Probability != 100 {
		t.Fatalf("expected won status and 100%% probability, got status=%s prob=%d", moved.Status, moved.Probability)
	}
	if len(activities.items) != 2 {
		t.Fatalf("expected stage change activity recorded, got %d", len(activities.items))
	}
	if len(publisher.events) != 2 || publisher.events[1].event.Type != domain.EventDealStageChanged {
		t.Fatalf("expected deal.stage_changed event published")
	}
	if len(cache.deleted) < 2 {
		t.Fatalf("expected dashboard cache invalidated on create and move")
	}
}
