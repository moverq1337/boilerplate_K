package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	List(ctx context.Context, p Pagination) (PageResult[User], error)
	Update(ctx context.Context, user *User) error
	Count(ctx context.Context) (int64, error)
}

type CompanyRepository interface {
	Create(ctx context.Context, company *Company) error
	GetByID(ctx context.Context, id uuid.UUID) (*Company, error)
	List(ctx context.Context, filter CompanyFilter) (PageResult[Company], error)
	Update(ctx context.Context, company *Company) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type ContactRepository interface {
	Create(ctx context.Context, contact *Contact) error
	GetByID(ctx context.Context, id uuid.UUID) (*Contact, error)
	List(ctx context.Context, filter ContactFilter) (PageResult[Contact], error)
	Update(ctx context.Context, contact *Contact) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type DealRepository interface {
	ListStages(ctx context.Context) ([]PipelineStage, error)
	GetStageByID(ctx context.Context, id uuid.UUID) (*PipelineStage, error)
	Create(ctx context.Context, deal *Deal) error
	GetByID(ctx context.Context, id uuid.UUID) (*Deal, error)
	List(ctx context.Context, filter DealFilter) (PageResult[Deal], error)
	Update(ctx context.Context, deal *Deal) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type TaskRepository interface {
	Create(ctx context.Context, task *Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*Task, error)
	List(ctx context.Context, filter TaskFilter) (PageResult[Task], error)
	Update(ctx context.Context, task *Task) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindDueReminders(ctx context.Context, now time.Time) ([]Task, error)
	MarkReminderSent(ctx context.Context, id uuid.UUID) error
}

type ActivityRepository interface {
	Create(ctx context.Context, activity *Activity) error
	List(ctx context.Context, filter ActivityFilter) (PageResult[Activity], error)
}

type AnalyticsRepository interface {
	GetDashboardStats(ctx context.Context) (*DashboardAnalytics, error)
}

type CachePort interface {
	GetJSON(ctx context.Context, key string, dest any) (bool, error)
	SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
}

type RefreshTokenStore interface {
	Store(ctx context.Context, tokenID string, userID uuid.UUID, ttl time.Duration) error
	Exists(ctx context.Context, tokenID string) (bool, error)
	Revoke(ctx context.Context, tokenID string) error
}

type EventPublisher interface {
	Publish(ctx context.Context, topic string, event DomainEvent) error
}

type TokenManager interface {
	GeneratePair(user *User) (*AuthTokens, string, time.Duration, error)
	ParseAccessToken(token string) (*TokenClaims, error)
	ParseRefreshToken(token string) (*TokenClaims, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type PaymentRepository interface {
	Create(ctx context.Context, payment *Payment) error
	GetByID(ctx context.Context, id uuid.UUID) (*Payment, error)
	GetByExternalID(ctx context.Context, externalID string) (*Payment, error)
	List(ctx context.Context, filter PaymentFilter) (PageResult[Payment], error)
	Update(ctx context.Context, payment *Payment) error
}

type PaymentGateway interface {
	CreatePayment(ctx context.Context, req GatewayCreatePaymentRequest) (*GatewayPaymentResult, error)
	GetPayment(ctx context.Context, externalID string) (*GatewayPaymentResult, error)
	IsMock() bool
}

type EmailSender interface {
	Send(ctx context.Context, msg EmailMessage) error
}
