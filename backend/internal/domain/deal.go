package domain

import (
	"time"

	"github.com/google/uuid"
)

type DealStatus string

const (
	DealStatusOpen DealStatus = "open"
	DealStatusWon  DealStatus = "won"
	DealStatusLost DealStatus = "lost"
)

type PipelineStage struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Position    int       `json:"position"`
	Color       string    `json:"color"`
	Probability int       `json:"probability"`
	IsWon       bool      `json:"is_won"`
	IsLost      bool      `json:"is_lost"`
}

type Deal struct {
	ID                uuid.UUID      `json:"id"`
	Title             string         `json:"title"`
	Amount            float64        `json:"amount"`
	Currency          string         `json:"currency"`
	StageID           uuid.UUID      `json:"stage_id"`
	Stage             *PipelineStage `json:"stage,omitempty"`
	Status            DealStatus     `json:"status"`
	Probability       int            `json:"probability"`
	ExpectedCloseDate *time.Time     `json:"expected_close_date,omitempty"`
	CompanyID         *uuid.UUID     `json:"company_id,omitempty"`
	CompanyName       string         `json:"company_name,omitempty"`
	ContactID         *uuid.UUID     `json:"contact_id,omitempty"`
	ContactName       string         `json:"contact_name,omitempty"`
	OwnerID           uuid.UUID      `json:"owner_id"`
	OwnerName         string         `json:"owner_name,omitempty"`
	Position          int            `json:"position"`
	Description       string         `json:"description"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

type DealFilter struct {
	Pagination
	StageID   *uuid.UUID
	Status    *DealStatus
	OwnerID   *uuid.UUID
	CompanyID *uuid.UUID
}
