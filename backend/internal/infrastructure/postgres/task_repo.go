package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, t *domain.Task) error {
	var entityType *string
	if t.EntityType != nil {
		s := string(*t.EntityType)
		entityType = &s
	}

	model := TaskModel{
		ID:           t.ID,
		Title:        t.Title,
		Description:  t.Description,
		Status:       string(t.Status),
		Priority:     string(t.Priority),
		DueDate:      t.DueDate,
		RemindAt:     t.RemindAt,
		ReminderSent: t.ReminderSent,
		EntityType:   entityType,
		EntityID:     t.EntityID,
		AssigneeID:   t.AssigneeID,
		CreatedByID:  t.CreatedByID,
		CompletedAt:  t.CompletedAt,
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
	}
	return r.db.WithContext(ctx).Create(&model).Error
}

func (r *TaskRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	var model TaskModel
	if err := r.db.WithContext(ctx).Preload("Assignee").First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	task := model.ToDomain()
	return &task, nil
}

func (r *TaskRepository) List(ctx context.Context, filter domain.TaskFilter) (domain.PageResult[domain.Task], error) {
	filter.Normalize()
	q := r.db.WithContext(ctx).Model(&TaskModel{})

	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		q = q.Where("title ILIKE ? OR description ILIKE ?", like, like)
	}
	if filter.Status != nil {
		q = q.Where("status = ?", string(*filter.Status))
	}
	if filter.Priority != nil {
		q = q.Where("priority = ?", string(*filter.Priority))
	}
	if filter.AssigneeID != nil {
		q = q.Where("assignee_id = ?", *filter.AssigneeID)
	}
	if filter.EntityType != nil {
		q = q.Where("entity_type = ?", string(*filter.EntityType))
	}
	if filter.EntityID != nil {
		q = q.Where("entity_id = ?", *filter.EntityID)
	}
	if filter.Overdue {
		q = q.Where("status <> ? AND due_date IS NOT NULL AND due_date < ?", string(domain.TaskStatusDone), time.Now().UTC())
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return domain.PageResult[domain.Task]{}, err
	}

	var models []TaskModel
	if err := q.
		Preload("Assignee").
		Order("CASE WHEN status = 'done' THEN 1 ELSE 0 END ASC, due_date ASC NULLS LAST, created_at DESC").
		Offset(filter.Offset()).
		Limit(filter.PageSize).
		Find(&models).Error; err != nil {
		return domain.PageResult[domain.Task]{}, err
	}

	items := make([]domain.Task, 0, len(models))
	for _, m := range models {
		items = append(items, m.ToDomain())
	}
	return domain.NewPageResult(items, total, filter.Pagination), nil
}

func (r *TaskRepository) Update(ctx context.Context, t *domain.Task) error {
	var entityType *string
	if t.EntityType != nil {
		s := string(*t.EntityType)
		entityType = &s
	}

	res := r.db.WithContext(ctx).Model(&TaskModel{}).Where("id = ?", t.ID).Updates(map[string]any{
		"title":         t.Title,
		"description":   t.Description,
		"status":        string(t.Status),
		"priority":      string(t.Priority),
		"due_date":      t.DueDate,
		"remind_at":     t.RemindAt,
		"reminder_sent": t.ReminderSent,
		"entity_type":   entityType,
		"entity_id":     t.EntityID,
		"assignee_id":   t.AssigneeID,
		"completed_at":  t.CompletedAt,
		"updated_at":    t.UpdatedAt,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *TaskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&TaskModel{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *TaskRepository) FindDueReminders(ctx context.Context, now time.Time) ([]domain.Task, error) {
	var models []TaskModel
	err := r.db.WithContext(ctx).
		Preload("Assignee").
		Where("status <> ? AND reminder_sent = FALSE AND remind_at IS NOT NULL AND remind_at <= ?", string(domain.TaskStatusDone), now).
		Limit(100).
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.Task, 0, len(models))
	for _, m := range models {
		out = append(out, m.ToDomain())
	}
	return out, nil
}

func (r *TaskRepository) MarkReminderSent(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&TaskModel{}).Where("id = ?", id).Update("reminder_sent", true).Error
}
