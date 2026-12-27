package domain

import (
	"time"

	"github.com/google/uuid"
)

type Company struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Industry      string    `json:"industry"`
	Website       string    `json:"website"`
	Phone         string    `json:"phone"`
	Address       string    `json:"address"`
	Notes         string    `json:"notes"`
	OwnerID       uuid.UUID `json:"owner_id"`
	OwnerName     string    `json:"owner_name,omitempty"`
	ContactsCount int64     `json:"contacts_count"`
	DealsCount    int64     `json:"deals_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CompanyFilter struct {
	Pagination
	Industry string
	OwnerID  *uuid.UUID
}
