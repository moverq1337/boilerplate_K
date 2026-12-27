package domain

import (
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusPending           PaymentStatus = "pending"
	PaymentStatusWaitingForCapture PaymentStatus = "waiting_for_capture"
	PaymentStatusSucceeded         PaymentStatus = "succeeded"
	PaymentStatusCanceled          PaymentStatus = "canceled"
)

func (s PaymentStatus) IsValid() bool {
	switch s {
	case PaymentStatusPending, PaymentStatusWaitingForCapture, PaymentStatusSucceeded, PaymentStatusCanceled:
		return true
	default:
		return false
	}
}

type Payment struct {
	ID              uuid.UUID     `json:"id"`
	DealID          *uuid.UUID    `json:"deal_id,omitempty"`
	DealTitle       string        `json:"deal_title,omitempty"`
	ContactID       *uuid.UUID    `json:"contact_id,omitempty"`
	ContactEmail    string        `json:"contact_email,omitempty"`
	Provider        string        `json:"provider"`
	ExternalID      string        `json:"external_id"`
	IdempotenceKey  string        `json:"idempotence_key"`
	Amount          float64       `json:"amount"`
	Currency        string        `json:"currency"`
	Status          PaymentStatus `json:"status"`
	ConfirmationURL string        `json:"confirmation_url,omitempty"`
	Description     string        `json:"description"`
	PaidAt          *time.Time    `json:"paid_at,omitempty"`
	CreatedByID     uuid.UUID     `json:"created_by_id"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

type PaymentFilter struct {
	Pagination
	DealID *uuid.UUID
	Status *PaymentStatus
}

type GatewayCreatePaymentRequest struct {
	IdempotenceKey string
	Amount         float64
	Currency       string
	Description    string
	ReturnURL      string
	CustomerEmail  string
	Metadata       map[string]string
}

type GatewayPaymentResult struct {
	ExternalID      string
	Status          PaymentStatus
	ConfirmationURL string
	Paid            bool
}

type EmailMessage struct {
	To       string
	Subject  string
	TextBody string
	HTMLBody string
}
