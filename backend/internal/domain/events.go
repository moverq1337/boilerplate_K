package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	EventDealCreated      = "deal.created"
	EventDealStageChanged = "deal.stage_changed"
	EventDealDeleted      = "deal.deleted"
	EventTaskCreated      = "task.created"
	EventTaskCompleted    = "task.completed"
	EventTaskReminderDue  = "task.reminder_due"
	EventCompanyCreated   = "company.created"
	EventContactCreated   = "contact.created"
	EventPaymentCreated   = "payment.created"
	EventPaymentSucceeded = "payment.succeeded"
	EventPaymentCanceled  = "payment.canceled"
)

type DomainEvent struct {
	ID         uuid.UUID      `json:"id"`
	Type       string         `json:"type"`
	EntityType string         `json:"entity_type"`
	EntityID   uuid.UUID      `json:"entity_id"`
	ActorID    uuid.UUID      `json:"actor_id"`
	Payload    map[string]any `json:"payload,omitempty"`
	OccurredAt time.Time      `json:"occurred_at"`
}

func NewDomainEvent(eventType, entityType string, entityID, actorID uuid.UUID, payload map[string]any) DomainEvent {
	return DomainEvent{
		ID:         uuid.New(),
		Type:       eventType,
		EntityType: entityType,
		EntityID:   entityID,
		ActorID:    actorID,
		Payload:    payload,
		OccurredAt: time.Now().UTC(),
	}
}
