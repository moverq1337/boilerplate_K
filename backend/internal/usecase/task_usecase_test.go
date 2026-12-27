package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/google/uuid"
)

type memTaskRepo struct {
	tasks map[uuid.UUID]*domain.Task
}

func newMemTaskRepo() *memTaskRepo {
	return &memTaskRepo{tasks: make(map[uuid.UUID]*domain.Task)}
}

func (r *memTaskRepo) Create(_ context.Context, t *domain.Task) error {
	cp := *t
	r.tasks[t.ID] = &cp
	return nil
}

func (r *memTaskRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Task, error) {
	t, ok := r.tasks[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *t
	return &cp, nil
}

func (r *memTaskRepo) List(_ context.Context, filter domain.TaskFilter) (domain.PageResult[domain.Task], error) {
	items := make([]domain.Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		items = append(items, *t)
	}
	return domain.NewPageResult(items, int64(len(items)), filter.Pagination), nil
}

func (r *memTaskRepo) Update(_ context.Context, t *domain.Task) error {
	cp := *t
	r.tasks[t.ID] = &cp
	return nil
}

func (r *memTaskRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(r.tasks, id)
	return nil
}

func (r *memTaskRepo) FindDueReminders(_ context.Context, now time.Time) ([]domain.Task, error) {
	var due []domain.Task
	for _, t := range r.tasks {
		if t.Status != domain.TaskStatusDone && !t.ReminderSent && t.RemindAt != nil && !t.RemindAt.After(now) {
			due = append(due, *t)
		}
	}
	return due, nil
}

func (r *memTaskRepo) MarkReminderSent(_ context.Context, id uuid.UUID) error {
	if t, ok := r.tasks[id]; ok {
		t.ReminderSent = true
	}
	return nil
}

func TestTaskUseCase_CompleteAndReminders(t *testing.T) {
	ctx := context.Background()
	repo := newMemTaskRepo()
	cache := &spyCache{}
	pub := &spyPublisher{}

	uc := usecase.NewTaskUseCase(repo, cache, pub, "crm.events", "crm.reminders", nil)
	actorID := uuid.New()
	remindAt := time.Now().UTC().Add(-5 * time.Minute)

	task, err := uc.Create(ctx, actorID, usecase.TaskInput{
		Title:    "Follow up with client",
		Priority: domain.TaskPriorityHigh,
		RemindAt: &remindAt,
	})
	if err != nil {
		t.Fatalf("unexpected task create error: %v", err)
	}

	dispatched, err := uc.DispatchDueReminders(ctx, time.Now().UTC())
	if err != nil {
		t.Fatalf("unexpected reminder dispatch error: %v", err)
	}
	if dispatched != 1 {
		t.Fatalf("expected 1 reminder dispatched, got %d", dispatched)
	}

	// Second dispatch should send 0 because ReminderSent is now true.
	dispatchedAgain, err := uc.DispatchDueReminders(ctx, time.Now().UTC())
	if err != nil || dispatchedAgain != 0 {
		t.Fatalf("expected 0 reminders on second pass, got %d (err=%v)", dispatchedAgain, err)
	}

	// Completing the task sets CompletedAt and emits task.completed
	done, err := uc.UpdateStatus(ctx, actorID, task.ID, domain.TaskStatusDone)
	if err != nil {
		t.Fatalf("unexpected update status error: %v", err)
	}
	if done.CompletedAt == nil {
		t.Fatalf("expected CompletedAt to be set")
	}

	foundReminder := false
	foundCompleted := false
	for _, e := range pub.events {
		if e.topic == "crm.reminders" && e.event.Type == domain.EventTaskReminderDue {
			foundReminder = true
		}
		if e.topic == "crm.events" && e.event.Type == domain.EventTaskCompleted {
			foundCompleted = true
		}
	}
	if !foundReminder || !foundCompleted {
		t.Fatalf("expected both reminder and completed events, foundReminder=%v foundCompleted=%v", foundReminder, foundCompleted)
	}
}
