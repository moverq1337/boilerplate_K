package domain

import (
	"time"

	"github.com/google/uuid"
)

type EntityType string

const (
	EntityCompany EntityType = "company"
	EntityContact EntityType = "contact"
	EntityDeal    EntityType = "deal"
)

func (e EntityType) IsValid() bool {
	switch e {
	case EntityCompany, EntityContact, EntityDeal:
		return true
	default:
		return false
	}
}

type ActivityType string

const (
	ActivityNote    ActivityType = "note"
	ActivityCall    ActivityType = "call"
	ActivityEmail   ActivityType = "email"
	ActivityMeeting ActivityType = "meeting"
	ActivitySystem  ActivityType = "system"
)

func (t ActivityType) IsValid() bool {
	switch t {
	case ActivityNote, ActivityCall, ActivityEmail, ActivityMeeting, ActivitySystem:
		return true
	default:
		return false
	}
}

type Activity struct {
	ID         uuid.UUID    `json:"id"`
	Type       ActivityType `json:"type"`
	EntityType EntityType   `json:"entity_type"`
	EntityID   uuid.UUID    `json:"entity_id"`
	Title      string       `json:"title"`
	Body       string       `json:"body"`
	AuthorID   uuid.UUID    `json:"author_id"`
	AuthorName string       `json:"author_name,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`
}

type ActivityFilter struct {
	Pagination
	EntityType *EntityType
	EntityID   *uuid.UUID
	Type       *ActivityType
}
