package usecase_test

import (
	"context"
	"testing"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/infrastructure/yookassa"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/google/uuid"
)

type spyEmailSender struct {
	sent []domain.EmailMessage
}

func (s *spyEmailSender) Send(_ context.Context, msg domain.EmailMessage) error {
	s.sent = append(s.sent, msg)
	return nil
}

type memPaymentRepo struct {
	items map[uuid.UUID]*domain.Payment
}

func newMemPaymentRepo() *memPaymentRepo {
	return &memPaymentRepo{items: make(map[uuid.UUID]*domain.Payment)}
}

func (r *memPaymentRepo) Create(_ context.Context, p *domain.Payment) error {
	cp := *p
	r.items[p.ID] = &cp
	return nil
}

func (r *memPaymentRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Payment, error) {
	p, ok := r.items[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (r *memPaymentRepo) GetByExternalID(_ context.Context, extID string) (*domain.Payment, error) {
	for _, p := range r.items {
		if p.ExternalID == extID {
			cp := *p
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *memPaymentRepo) List(_ context.Context, filter domain.PaymentFilter) (domain.PageResult[domain.Payment], error) {
	list := make([]domain.Payment, 0, len(r.items))
	for _, p := range r.items {
		list = append(list, *p)
	}
	return domain.NewPageResult(list, int64(len(list)), filter.Pagination), nil
}

func (r *memPaymentRepo) Update(_ context.Context, p *domain.Payment) error {
	cp := *p
	r.items[p.ID] = &cp
	return nil
}

func TestPaymentUseCase_CreateAndWebhookReceipt(t *testing.T) {
	ctx := context.Background()
	paymentRepo := newMemPaymentRepo()
	activities := &spyActivityRepo{}
	pub := &spyPublisher{}
	mailer := &spyEmailSender{}
	notifUC := usecase.NewNotificationUseCase(mailer, activities, nil, nil)
	gw := yookassa.NewMockClient()

	uc := usecase.NewPaymentUseCase(
		paymentRepo,
		nil,
		nil,
		activities,
		gw,
		notifUC,
		pub,
		"crm.events",
		"http://localhost/payments",
		nil,
	)

	actorID := uuid.New()
	dealID := uuid.New()
	payment, err := uc.Create(ctx, actorID, usecase.CreatePaymentInput{
		DealID:      &dealID,
		Amount:      15000,
		Currency:    "RUB",
		Description: "Тестовый счет",
	})
	if err != nil {
		t.Fatalf("unexpected create payment error: %v", err)
	}
	if payment.Status != domain.PaymentStatusPending || payment.ConfirmationURL == "" {
		t.Fatalf("expected pending payment with confirmation url, got %+v", payment)
	}

	// Attach contact email so webhook triggers receipt email via SMTP
	paymentRepo.items[payment.ID].ContactEmail = "client@example.com"

	updated, err := uc.HandleWebhook(ctx, "payment.succeeded", payment.ExternalID, domain.PaymentStatusSucceeded)
	if err != nil {
		t.Fatalf("unexpected webhook error: %v", err)
	}
	if updated.Status != domain.PaymentStatusSucceeded || updated.PaidAt == nil {
		t.Fatalf("expected succeeded status with PaidAt, got %+v", updated)
	}
	if len(mailer.sent) != 1 || mailer.sent[0].To != "client@example.com" {
		t.Fatalf("expected receipt email sent to client, got %+v", mailer.sent)
	}
	if len(activities.items) != 2 {
		t.Fatalf("expected 2 deal activities (created + succeeded), got %d", len(activities.items))
	}
}

func TestNotificationUseCase_SendEmailLogsActivity(t *testing.T) {
	ctx := context.Background()
	mailer := &spyEmailSender{}
	activities := &spyActivityRepo{}
	uc := usecase.NewNotificationUseCase(mailer, activities, nil, nil)

	entityType := domain.EntityContact
	entityID := uuid.New()
	err := uc.SendEmail(ctx, uuid.New(), usecase.SendEmailInput{
		To:         "lead@company.example",
		Subject:    "Коммерческое предложение",
		Body:       "Отправляем детали тарифа.",
		EntityType: &entityType,
		EntityID:   &entityID,
	})
	if err != nil {
		t.Fatalf("unexpected send email error: %v", err)
	}
	if len(mailer.sent) != 1 {
		t.Fatalf("expected 1 email sent, got %d", len(mailer.sent))
	}
	if len(activities.items) != 1 || activities.items[0].Type != domain.ActivityEmail {
		t.Fatalf("expected email activity logged, got %+v", activities.items)
	}
}
