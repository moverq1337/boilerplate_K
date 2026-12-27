package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ContactRepository struct {
	db *gorm.DB
}

func NewContactRepository(db *gorm.DB) *ContactRepository {
	return &ContactRepository{db: db}
}

func (r *ContactRepository) Create(ctx context.Context, c *domain.Contact) error {
	model := ContactModel{
		ID:        c.ID,
		FirstName: c.FirstName,
		LastName:  c.LastName,
		Email:     c.Email,
		Phone:     c.Phone,
		Position:  c.Position,
		CompanyID: c.CompanyID,
		OwnerID:   c.OwnerID,
		Notes:     c.Notes,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
	return r.db.WithContext(ctx).Create(&model).Error
}

func (r *ContactRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Contact, error) {
	var model ContactModel
	if err := r.db.WithContext(ctx).Preload("Company").Preload("Owner").First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	contact := model.ToDomain()
	return &contact, nil
}

func (r *ContactRepository) List(ctx context.Context, filter domain.ContactFilter) (domain.PageResult[domain.Contact], error) {
	filter.Normalize()
	q := r.db.WithContext(ctx).Model(&ContactModel{})

	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		q = q.Where("first_name ILIKE ? OR last_name ILIKE ? OR email ILIKE ? OR phone ILIKE ? OR position ILIKE ?", like, like, like, like, like)
	}
	if filter.CompanyID != nil {
		q = q.Where("company_id = ?", *filter.CompanyID)
	}
	if filter.OwnerID != nil {
		q = q.Where("owner_id = ?", *filter.OwnerID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return domain.PageResult[domain.Contact]{}, err
	}

	var models []ContactModel
	if err := q.Preload("Company").Preload("Owner").Order("created_at DESC").Offset(filter.Offset()).Limit(filter.PageSize).Find(&models).Error; err != nil {
		return domain.PageResult[domain.Contact]{}, err
	}

	items := make([]domain.Contact, 0, len(models))
	for _, m := range models {
		items = append(items, m.ToDomain())
	}
	return domain.NewPageResult(items, total, filter.Pagination), nil
}

func (r *ContactRepository) Update(ctx context.Context, c *domain.Contact) error {
	res := r.db.WithContext(ctx).Model(&ContactModel{}).Where("id = ?", c.ID).Updates(map[string]any{
		"first_name": c.FirstName,
		"last_name":  c.LastName,
		"email":      c.Email,
		"phone":      c.Phone,
		"position":   c.Position,
		"company_id": c.CompanyID,
		"owner_id":   c.OwnerID,
		"notes":      c.Notes,
		"updated_at": c.UpdatedAt,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ContactRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&ContactModel{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
