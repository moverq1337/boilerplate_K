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

type PaymentUseCase struct {
	repo          domain.PaymentRepository
	deals         domain.DealRepository
	contacts      domain.ContactRepository
	activities    domain.ActivityRepository
	gateway       domain.PaymentGateway
	notifications *NotificationUseCase
	publisher     domain.EventPublisher
	eventsTopic   string
	returnURL     string
	logger        *slog.Logger
}

func NewPaymentUseCase(
	repo domain.PaymentRepository,
	deals domain.DealRepository,
	contacts domain.ContactRepository,
	activities domain.ActivityRepository,
	gateway domain.PaymentGateway,
	notifications *NotificationUseCase,
	publisher domain.EventPublisher,
	eventsTopic string,
	returnURL string,
	logger *slog.Logger,
) *PaymentUseCase {
	return &PaymentUseCase{
		repo:          repo,
		deals:         deals,
		contacts:      contacts,
		activities:    activities,
		gateway:       gateway,
		notifications: notifications,
		publisher:     publisher,
		eventsTopic:   eventsTopic,
		returnURL:     returnURL,
		logger:        logger,
	}
}

type CreatePaymentInput struct {
	DealID      *uuid.UUID
	ContactID   *uuid.UUID
	Amount      float64
	Currency    string
	Description string
	ReturnURL   string
}

func (uc *PaymentUseCase) Create(ctx context.Context, actorID uuid.UUID, in CreatePaymentInput) (*domain.Payment, error) {
	if in.Amount <= 0 {
		return nil, fmt.Errorf("%w: amount must be greater than zero", domain.ErrInvalidInput)
	}

	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = "RUB"
	}

	var customerEmail string
	var dealTitle string
	contactID := in.ContactID

	if in.DealID != nil && uc.deals != nil {
		deal, err := uc.deals.GetByID(ctx, *in.DealID)
		if err != nil {
			return nil, fmt.Errorf("%w: deal not found", domain.ErrInvalidInput)
		}
		dealTitle = deal.Title
		if contactID == nil {
			contactID = deal.ContactID
		}
	}

	if contactID != nil && uc.contacts != nil {
		if contact, err := uc.contacts.GetByID(ctx, *contactID); err == nil {
			customerEmail = contact.Email
		}
	}

	description := strings.TrimSpace(in.Description)
	if description == "" {
		if dealTitle != "" {
			description = fmt.Sprintf("Оплата по сделке \"%s\"", dealTitle)
		} else {
			description = "Оплата счета CRM"
		}
	}

	returnURL := strings.TrimSpace(in.ReturnURL)
	if returnURL == "" {
		returnURL = uc.returnURL
	}

	paymentID := uuid.New()
	idempotenceKey := uuid.NewString()
	metadata := map[string]string{
		"crm_payment_id": paymentID.String(),
	}
	if in.DealID != nil {
		metadata["deal_id"] = in.DealID.String()
	}

	gwRes, err := uc.gateway.CreatePayment(ctx, domain.GatewayCreatePaymentRequest{
		IdempotenceKey: idempotenceKey,
		Amount:         in.Amount,
		Currency:       currency,
		Description:    description,
		ReturnURL:      returnURL,
		CustomerEmail:  customerEmail,
		Metadata:       metadata,
	})
	if err != nil {
		return nil, fmt.Errorf("create yookassa payment: %w", err)
	}

	now := time.Now().UTC()
	payment := &domain.Payment{
		ID:              paymentID,
		DealID:          in.DealID,
		ContactID:       contactID,
		Provider:        "yookassa",
		ExternalID:      gwRes.ExternalID,
		IdempotenceKey:  idempotenceKey,
		Amount:          in.Amount,
		Currency:        currency,
		Status:          gwRes.Status,
		ConfirmationURL: gwRes.ConfirmationURL,
		Description:     description,
		CreatedByID:     actorID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := uc.repo.Create(ctx, payment); err != nil {
		return nil, err
	}

	if uc.activities != nil && in.DealID != nil {
		_ = uc.activities.Create(ctx, &domain.Activity{
			ID:         uuid.New(),
			Type:       domain.ActivitySystem,
			EntityType: domain.EntityDeal,
			EntityID:   *in.DealID,
			Title:      "Выставлен счет через ЮKassa",
			Body:       fmt.Sprintf("Сумма: %.2f %s (ID: %s)", payment.Amount, payment.Currency, payment.ExternalID),
			AuthorID:   actorID,
			CreatedAt:  now,
		})
	}

	if uc.publisher != nil {
		evt := domain.NewDomainEvent(domain.EventPaymentCreated, "payment", payment.ID, actorID, map[string]any{
			"external_id": payment.ExternalID,
			"amount":      payment.Amount,
			"currency":    payment.Currency,
			"deal_id":     payment.DealID,
		})
		_ = uc.publisher.Publish(ctx, uc.eventsTopic, evt)
	}

	return uc.repo.GetByID(ctx, payment.ID)
}

func (uc *PaymentUseCase) List(ctx context.Context, filter domain.PaymentFilter) (domain.PageResult[domain.Payment], error) {
	filter.Normalize()
	return uc.repo.List(ctx, filter)
}

func (uc *PaymentUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
	return uc.repo.GetByID(ctx, id)
}

// HandleWebhook processes YooKassa notification webhooks (payment.succeeded / payment.canceled).
func (uc *PaymentUseCase) HandleWebhook(ctx context.Context, eventName, externalID string, webhookStatus domain.PaymentStatus) (*domain.Payment, error) {
	if strings.TrimSpace(externalID) == "" {
		return nil, fmt.Errorf("%w: external payment id is required", domain.ErrInvalidInput)
	}

	payment, err := uc.repo.GetByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}

	nextStatus := webhookStatus
	// Official YooKassa security practice: verify real payment status via GET /payments/{id} in live mode.
	if uc.gateway != nil && !uc.gateway.IsMock() {
		verified, err := uc.gateway.GetPayment(ctx, externalID)
		if err != nil {
			return nil, fmt.Errorf("verify yookassa payment status: %w", err)
		}
		nextStatus = verified.Status
	} else if nextStatus == "" {
		switch eventName {
		case "payment.succeeded":
			nextStatus = domain.PaymentStatusSucceeded
		case "payment.canceled":
			nextStatus = domain.PaymentStatusCanceled
		default:
			nextStatus = payment.Status
		}
	}

	return uc.applyStatusTransition(ctx, payment, nextStatus, payment.CreatedByID)
}

// SyncStatus fetches live status from YooKassa or lets developers simulate status transitions in mock mode.
func (uc *PaymentUseCase) SyncStatus(ctx context.Context, actorID, id uuid.UUID, simulatedStatus *domain.PaymentStatus) (*domain.Payment, error) {
	payment, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	var nextStatus domain.PaymentStatus
	if uc.gateway.IsMock() && simulatedStatus != nil {
		if !simulatedStatus.IsValid() {
			return nil, fmt.Errorf("%w: invalid payment status", domain.ErrInvalidInput)
		}
		nextStatus = *simulatedStatus
	} else {
		res, err := uc.gateway.GetPayment(ctx, payment.ExternalID)
		if err != nil {
			return nil, fmt.Errorf("sync yookassa payment: %w", err)
		}
		nextStatus = res.Status
	}

	return uc.applyStatusTransition(ctx, payment, nextStatus, actorID)
}

func (uc *PaymentUseCase) applyStatusTransition(
	ctx context.Context,
	payment *domain.Payment,
	nextStatus domain.PaymentStatus,
	actorID uuid.UUID,
) (*domain.Payment, error) {
	if !nextStatus.IsValid() || payment.Status == nextStatus {
		return payment, nil
	}

	now := time.Now().UTC()
	payment.Status = nextStatus
	payment.UpdatedAt = now
	if nextStatus == domain.PaymentStatusSucceeded {
		payment.PaidAt = &now
	}

	if err := uc.repo.Update(ctx, payment); err != nil {
		return nil, err
	}

	if uc.activities != nil && payment.DealID != nil {
		title := "Обновлен статус оплаты ЮKassa"
		if nextStatus == domain.PaymentStatusSucceeded {
			title = "Оплата через ЮKassa получена"
		} else if nextStatus == domain.PaymentStatusCanceled {
			title = "Оплата через ЮKassa отменена"
		}
		_ = uc.activities.Create(ctx, &domain.Activity{
			ID:         uuid.New(),
			Type:       domain.ActivitySystem,
			EntityType: domain.EntityDeal,
			EntityID:   *payment.DealID,
			Title:      title,
			Body:       fmt.Sprintf("Платеж %s (%.2f %s) перешел в статус \"%s\"", payment.ExternalID, payment.Amount, payment.Currency, nextStatus),
			AuthorID:   actorID,
			CreatedAt:  now,
		})
	}

	if uc.publisher != nil {
		eventType := ""
		if nextStatus == domain.PaymentStatusSucceeded {
			eventType = domain.EventPaymentSucceeded
		} else if nextStatus == domain.PaymentStatusCanceled {
			eventType = domain.EventPaymentCanceled
		}
		if eventType != "" {
			evt := domain.NewDomainEvent(eventType, "payment", payment.ID, actorID, map[string]any{
				"external_id": payment.ExternalID,
				"amount":      payment.Amount,
				"currency":    payment.Currency,
				"deal_id":     payment.DealID,
			})
			_ = uc.publisher.Publish(ctx, uc.eventsTopic, evt)
		}
	}

	if nextStatus == domain.PaymentStatusSucceeded && uc.notifications != nil && payment.ContactEmail != "" {
		uc.notifications.SendPaymentReceipt(ctx, payment.ContactEmail, payment)
	}

	return uc.repo.GetByID(ctx, payment.ID)
}
