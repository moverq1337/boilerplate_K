package domain

import (
	"time"

	"github.com/google/uuid"
)

type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"
)

func (s TaskStatus) IsValid() bool {
	switch s {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusDone:
		return true
	default:
		return false
	}
}

type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
)

func (p TaskPriority) IsValid() bool {
	switch p {
	case TaskPriorityLow, TaskPriorityMedium, TaskPriorityHigh:
		return true
	default:
		return false
	}
}

type Task struct {
	ID           uuid.UUID    `json:"id"`
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	Status       TaskStatus   `json:"status"`
	Priority     TaskPriority `json:"priority"`
	DueDate      *time.Time   `json:"due_date,omitempty"`
	RemindAt     *time.Time   `json:"remind_at,omitempty"`
	ReminderSent bool         `json:"reminder_sent"`
	EntityType   *EntityType  `json:"entity_type,omitempty"`
	EntityID     *uuid.UUID   `json:"entity_id,omitempty"`
	AssigneeID   uuid.UUID    `json:"assignee_id"`
	AssigneeName string       `json:"assignee_name,omitempty"`
	CreatedByID  uuid.UUID    `json:"created_by_id"`
	CompletedAt  *time.Time   `json:"completed_at,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

type TaskFilter struct {
	Pagination
	Status     *TaskStatus
	Priority   *TaskPriority
	AssigneeID *uuid.UUID
	EntityType *EntityType
	EntityID   *uuid.UUID
	Overdue    bool
}
