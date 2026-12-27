package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(ctx context.Context, p *domain.Payment) error {
	model := PaymentModel{
		ID:              p.ID,
		DealID:          p.DealID,
		ContactID:       p.ContactID,
		Provider:        p.Provider,
		ExternalID:      p.ExternalID,
		IdempotenceKey:  p.IdempotenceKey,
		Amount:          p.Amount,
		Currency:        p.Currency,
		Status:          string(p.Status),
		ConfirmationURL: p.ConfirmationURL,
		Description:     p.Description,
		PaidAt:          p.PaidAt,
		CreatedByID:     p.CreatedByID,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
	return r.db.WithContext(ctx).Create(&model).Error
}

func (r *PaymentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
	var model PaymentModel
	if err := r.db.WithContext(ctx).Preload("Deal").Preload("Contact").First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	p := model.ToDomain()
	return &p, nil
}

func (r *PaymentRepository) GetByExternalID(ctx context.Context, externalID string) (*domain.Payment, error) {
	var model PaymentModel
	if err := r.db.WithContext(ctx).Preload("Deal").Preload("Contact").First(&model, "external_id = ?", externalID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	p := model.ToDomain()
	return &p, nil
}

func (r *PaymentRepository) List(ctx context.Context, filter domain.PaymentFilter) (domain.PageResult[domain.Payment], error) {
	filter.Normalize()
	q := r.db.WithContext(ctx).Model(&PaymentModel{})

	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		q = q.Where("description ILIKE ? OR external_id ILIKE ?", like, like)
	}
	if filter.DealID != nil {
		q = q.Where("deal_id = ?", *filter.DealID)
	}
	if filter.Status != nil {
		q = q.Where("status = ?", string(*filter.Status))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return domain.PageResult[domain.Payment]{}, err
	}

	var models []PaymentModel
	if err := q.Preload("Deal").Preload("Contact").Order("created_at DESC").Offset(filter.Offset()).Limit(filter.PageSize).Find(&models).Error; err != nil {
		return domain.PageResult[domain.Payment]{}, err
	}

	items := make([]domain.Payment, 0, len(models))
	for _, m := range models {
		items = append(items, m.ToDomain())
	}
	return domain.NewPageResult(items, total, filter.Pagination), nil
}

func (r *PaymentRepository) Update(ctx context.Context, p *domain.Payment) error {
	res := r.db.WithContext(ctx).Model(&PaymentModel{}).Where("id = ?", p.ID).Updates(map[string]any{
		"status":           string(p.Status),
		"confirmation_url": p.ConfirmationURL,
		"paid_at":          p.PaidAt,
		"updated_at":       p.UpdatedAt,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
