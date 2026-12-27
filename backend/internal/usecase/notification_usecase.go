package usecase

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
)

type NotificationUseCase struct {
	mailer     domain.EmailSender
	activities domain.ActivityRepository
	users      domain.UserRepository
	logger     *slog.Logger
}

func NewNotificationUseCase(
	mailer domain.EmailSender,
	activities domain.ActivityRepository,
	users domain.UserRepository,
	logger *slog.Logger,
) *NotificationUseCase {
	return &NotificationUseCase{
		mailer:     mailer,
		activities: activities,
		users:      users,
		logger:     logger,
	}
}

type SendEmailInput struct {
	To         string
	Subject    string
	Body       string
	EntityType *domain.EntityType
	EntityID   *uuid.UUID
}

func (uc *NotificationUseCase) SendEmail(ctx context.Context, actorID uuid.UUID, in SendEmailInput) error {
	to := strings.TrimSpace(in.To)
	subject := strings.TrimSpace(in.Subject)
	body := strings.TrimSpace(in.Body)

	if to == "" || !strings.Contains(to, "@") {
		return fmt.Errorf("%w: valid recipient email is required", domain.ErrInvalidInput)
	}
	if subject == "" {
		return fmt.Errorf("%w: subject is required", domain.ErrInvalidInput)
	}
	if body == "" {
		return fmt.Errorf("%w: body is required", domain.ErrInvalidInput)
	}

	htmlBody := fmt.Sprintf("<div style=\"font-family:sans-serif;line-height:1.5\">%s</div>",
		strings.ReplaceAll(html.EscapeString(body), "\n", "<br/>"))

	if err := uc.mailer.Send(ctx, domain.EmailMessage{
		To:       to,
		Subject:  subject,
		TextBody: body,
		HTMLBody: htmlBody,
	}); err != nil {
		return fmt.Errorf("send email via smtp: %w", err)
	}

	if uc.activities != nil && in.EntityType != nil && in.EntityID != nil && in.EntityType.IsValid() {
		_ = uc.activities.Create(ctx, &domain.Activity{
			ID:         uuid.New(),
			Type:       domain.ActivityEmail,
			EntityType: *in.EntityType,
			EntityID:   *in.EntityID,
			Title:      "Отправлено письмо: " + subject,
			Body:       fmt.Sprintf("Кому: %s\n\n%s", to, body),
			AuthorID:   actorID,
			CreatedAt:  time.Now().UTC(),
		})
	}

	return nil
}

func (uc *NotificationUseCase) SendTaskReminder(ctx context.Context, assigneeID uuid.UUID, taskTitle string) error {
	if uc.mailer == nil || uc.users == nil {
		return nil
	}
	user, err := uc.users.GetByID(ctx, assigneeID)
	if err != nil || user.Email == "" {
		return err
	}

	subject := "Напоминание по задаче: " + taskTitle
	text := fmt.Sprintf("Здравствуйте, %s!\n\nНапоминаем о задаче в CRM: \"%s\".", user.FullName, taskTitle)
	htmlBody := fmt.Sprintf("<p>Здравствуйте, %s!</p><p>Напоминаем о задаче в CRM: <strong>%s</strong>.</p>",
		html.EscapeString(user.FullName), html.EscapeString(taskTitle))

	return uc.mailer.Send(ctx, domain.EmailMessage{
		To:       user.Email,
		Subject:  subject,
		TextBody: text,
		HTMLBody: htmlBody,
	})
}

func (uc *NotificationUseCase) SendPaymentReceipt(ctx context.Context, to string, payment *domain.Payment) {
	if uc.mailer == nil || strings.TrimSpace(to) == "" {
		return
	}
	subject := fmt.Sprintf("Оплата получена: %.2f %s", payment.Amount, payment.Currency)
	text := fmt.Sprintf("Платеж #%s на сумму %.2f %s успешно оплачен через ЮKassa.\nОписание: %s",
		payment.ExternalID, payment.Amount, payment.Currency, payment.Description)
	htmlBody := fmt.Sprintf(
		"<p>Платеж <strong>%s</strong> на сумму <strong>%.2f %s</strong> успешно оплачен через ЮKassa.</p><p>%s</p>",
		html.EscapeString(payment.ExternalID),
		payment.Amount,
		html.EscapeString(payment.Currency),
		html.EscapeString(payment.Description),
	)

	if err := uc.mailer.Send(ctx, domain.EmailMessage{
		To:       to,
		Subject:  subject,
		TextBody: text,
		HTMLBody: htmlBody,
	}); err != nil && uc.logger != nil {
		uc.logger.Warn("failed to send payment receipt email", "to", to, "error", err)
	}
}
