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

type TaskUseCase struct {
	repo           domain.TaskRepository
	cache          domain.CachePort
	publisher      domain.EventPublisher
	eventsTopic    string
	remindersTopic string
	logger         *slog.Logger
}

func NewTaskUseCase(
	repo domain.TaskRepository,
	cache domain.CachePort,
	publisher domain.EventPublisher,
	eventsTopic string,
	remindersTopic string,
	logger *slog.Logger,
) *TaskUseCase {
	return &TaskUseCase{
		repo:           repo,
		cache:          cache,
		publisher:      publisher,
		eventsTopic:    eventsTopic,
		remindersTopic: remindersTopic,
		logger:         logger,
	}
}

type TaskInput struct {
	Title       string
	Description string
	Status      domain.TaskStatus
	Priority    domain.TaskPriority
	DueDate     *time.Time
	RemindAt    *time.Time
	EntityType  *domain.EntityType
	EntityID    *uuid.UUID
	AssigneeID  *uuid.UUID
}

func (uc *TaskUseCase) Create(ctx context.Context, actorID uuid.UUID, in TaskInput) (*domain.Task, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: task title is required", domain.ErrInvalidInput)
	}

	status := in.Status
	if status == "" {
		status = domain.TaskStatusTodo
	}
	if !status.IsValid() {
		return nil, fmt.Errorf("%w: invalid task status", domain.ErrInvalidInput)
	}

	priority := in.Priority
	if priority == "" {
		priority = domain.TaskPriorityMedium
	}
	if !priority.IsValid() {
		return nil, fmt.Errorf("%w: invalid task priority", domain.ErrInvalidInput)
	}

	if in.EntityType != nil && !in.EntityType.IsValid() {
		return nil, fmt.Errorf("%w: invalid entity_type", domain.ErrInvalidInput)
	}

	assigneeID := actorID
	if in.AssigneeID != nil {
		assigneeID = *in.AssigneeID
	}

	now := time.Now().UTC()
	var completedAt *time.Time
	if status == domain.TaskStatusDone {
		completedAt = &now
	}

	task := &domain.Task{
		ID:          uuid.New(),
		Title:       title,
		Description: strings.TrimSpace(in.Description),
		Status:      status,
		Priority:    priority,
		DueDate:     in.DueDate,
		RemindAt:    in.RemindAt,
		EntityType:  in.EntityType,
		EntityID:    in.EntityID,
		AssigneeID:  assigneeID,
		CreatedByID: actorID,
		CompletedAt: completedAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.repo.Create(ctx, task); err != nil {
		return nil, err
	}

	if uc.publisher != nil {
		evt := domain.NewDomainEvent(domain.EventTaskCreated, "task", task.ID, actorID, map[string]any{
			"title":       task.Title,
			"priority":    task.Priority,
			"assignee_id": task.AssigneeID,
			"due_date":    task.DueDate,
		})
		if err := uc.publisher.Publish(ctx, uc.eventsTopic, evt); err != nil && uc.logger != nil {
			uc.logger.Warn("failed to publish task.created event", "error", err)
		}
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, task.ID)
}

func (uc *TaskUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *TaskUseCase) List(ctx context.Context, filter domain.TaskFilter) (domain.PageResult[domain.Task], error) {
	filter.Normalize()
	return uc.repo.List(ctx, filter)
}

func (uc *TaskUseCase) Update(ctx context.Context, actorID, id uuid.UUID, in TaskInput) (*domain.Task, error) {
	task, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: task title is required", domain.ErrInvalidInput)
	}

	if in.Status != "" {
		if !in.Status.IsValid() {
			return nil, fmt.Errorf("%w: invalid task status", domain.ErrInvalidInput)
		}
		prevStatus := task.Status
		task.Status = in.Status
		now := time.Now().UTC()
		if in.Status == domain.TaskStatusDone && prevStatus != domain.TaskStatusDone {
			task.CompletedAt = &now
			uc.publishCompleted(ctx, actorID, task)
		} else if in.Status != domain.TaskStatusDone {
			task.CompletedAt = nil
		}
	}

	if in.Priority != "" {
		if !in.Priority.IsValid() {
			return nil, fmt.Errorf("%w: invalid task priority", domain.ErrInvalidInput)
		}
		task.Priority = in.Priority
	}

	if in.EntityType != nil && !in.EntityType.IsValid() {
		return nil, fmt.Errorf("%w: invalid entity_type", domain.ErrInvalidInput)
	}

	task.Title = title
	task.Description = strings.TrimSpace(in.Description)
	task.DueDate = in.DueDate
	if in.RemindAt != nil && (task.RemindAt == nil || !in.RemindAt.Equal(*task.RemindAt)) {
		task.RemindAt = in.RemindAt
		task.ReminderSent = false
	} else if in.RemindAt == nil {
		task.RemindAt = nil
	}
	task.EntityType = in.EntityType
	task.EntityID = in.EntityID
	if in.AssigneeID != nil {
		task.AssigneeID = *in.AssigneeID
	}
	task.UpdatedAt = time.Now().UTC()

	if err := uc.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, task.ID)
}

func (uc *TaskUseCase) UpdateStatus(ctx context.Context, actorID, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	if !status.IsValid() {
		return nil, fmt.Errorf("%w: invalid task status", domain.ErrInvalidInput)
	}
	task, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	prevStatus := task.Status
	task.Status = status
	now := time.Now().UTC()
	if status == domain.TaskStatusDone {
		task.CompletedAt = &now
	} else {
		task.CompletedAt = nil
	}
	task.UpdatedAt = now

	if err := uc.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	if status == domain.TaskStatusDone && prevStatus != domain.TaskStatusDone {
		uc.publishCompleted(ctx, actorID, task)
	}

	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return uc.repo.GetByID(ctx, task.ID)
}

func (uc *TaskUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := uc.repo.Delete(ctx, id); err != nil {
		return err
	}
	invalidateDashboardCache(ctx, uc.cache, uc.logger)
	return nil
}

// DispatchDueReminders finds due unsent task reminders and emits Kafka reminder events.
func (uc *TaskUseCase) DispatchDueReminders(ctx context.Context, now time.Time) (int, error) {
	tasks, err := uc.repo.FindDueReminders(ctx, now)
	if err != nil {
		return 0, err
	}

	dispatched := 0
	for _, task := range tasks {
		if uc.publisher != nil {
			evt := domain.NewDomainEvent(domain.EventTaskReminderDue, "task", task.ID, task.AssigneeID, map[string]any{
				"title":       task.Title,
				"assignee_id": task.AssigneeID,
				"due_date":    task.DueDate,
				"remind_at":   task.RemindAt,
			})
			if err := uc.publisher.Publish(ctx, uc.remindersTopic, evt); err != nil {
				if uc.logger != nil {
					uc.logger.Warn("failed to publish task reminder event", "task_id", task.ID, "error", err)
				}
				continue
			}
		}
		if err := uc.repo.MarkReminderSent(ctx, task.ID); err != nil {
			if uc.logger != nil {
				uc.logger.Warn("failed to mark reminder sent", "task_id", task.ID, "error", err)
			}
			continue
		}
		dispatched++
	}
	return dispatched, nil
}

func (uc *TaskUseCase) publishCompleted(ctx context.Context, actorID uuid.UUID, task *domain.Task) {
	if uc.publisher == nil {
		return
	}
	evt := domain.NewDomainEvent(domain.EventTaskCompleted, "task", task.ID, actorID, map[string]any{
		"title": task.Title,
	})
	if err := uc.publisher.Publish(ctx, uc.eventsTopic, evt); err != nil && uc.logger != nil {
		uc.logger.Warn("failed to publish task.completed event", "error", err)
	}
}
