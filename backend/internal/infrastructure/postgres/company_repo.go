package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompanyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) *CompanyRepository {
	return &CompanyRepository{db: db}
}

func (r *CompanyRepository) Create(ctx context.Context, c *domain.Company) error {
	model := CompanyModel{
		ID:        c.ID,
		Name:      c.Name,
		Industry:  c.Industry,
		Website:   c.Website,
		Phone:     c.Phone,
		Address:   c.Address,
		Notes:     c.Notes,
		OwnerID:   c.OwnerID,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
	return r.db.WithContext(ctx).Create(&model).Error
}

func (r *CompanyRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	var model CompanyModel
	if err := r.db.WithContext(ctx).Preload("Owner").First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	var contactsCount, dealsCount int64
	_ = r.db.WithContext(ctx).Model(&ContactModel{}).Where("company_id = ?", id).Count(&contactsCount).Error
	_ = r.db.WithContext(ctx).Model(&DealModel{}).Where("company_id = ?", id).Count(&dealsCount).Error

	company := model.ToDomain(contactsCount, dealsCount)
	return &company, nil
}

func (r *CompanyRepository) List(ctx context.Context, filter domain.CompanyFilter) (domain.PageResult[domain.Company], error) {
	filter.Normalize()
	q := r.db.WithContext(ctx).Model(&CompanyModel{})

	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		q = q.Where("name ILIKE ? OR industry ILIKE ? OR phone ILIKE ?", like, like, like)
	}
	if filter.Industry != "" {
		q = q.Where("industry ILIKE ?", "%"+filter.Industry+"%")
	}
	if filter.OwnerID != nil {
		q = q.Where("owner_id = ?", *filter.OwnerID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return domain.PageResult[domain.Company]{}, err
	}

	var models []CompanyModel
	if err := q.Preload("Owner").Order("created_at DESC").Offset(filter.Offset()).Limit(filter.PageSize).Find(&models).Error; err != nil {
		return domain.PageResult[domain.Company]{}, err
	}

	ids := make([]uuid.UUID, 0, len(models))
	for _, m := range models {
		ids = append(ids, m.ID)
	}

	contactCounts := r.countByCompany(ctx, &ContactModel{}, ids)
	dealCounts := r.countByCompany(ctx, &DealModel{}, ids)

	items := make([]domain.Company, 0, len(models))
	for _, m := range models {
		items = append(items, m.ToDomain(contactCounts[m.ID], dealCounts[m.ID]))
	}
	return domain.NewPageResult(items, total, filter.Pagination), nil
}

func (r *CompanyRepository) Update(ctx context.Context, c *domain.Company) error {
	res := r.db.WithContext(ctx).Model(&CompanyModel{}).Where("id = ?", c.ID).Updates(map[string]any{
		"name":       c.Name,
		"industry":   c.Industry,
		"website":    c.Website,
		"phone":      c.Phone,
		"address":    c.Address,
		"notes":      c.Notes,
		"owner_id":   c.OwnerID,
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

func (r *CompanyRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&CompanyModel{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CompanyRepository) countByCompany(ctx context.Context, model any, companyIDs []uuid.UUID) map[uuid.UUID]int64 {
	counts := make(map[uuid.UUID]int64)
	if len(companyIDs) == 0 {
		return counts
	}
	type row struct {
		CompanyID uuid.UUID
		Total     int64
	}
	var rows []row
	_ = r.db.WithContext(ctx).Model(model).
		Select("company_id, COUNT(*) AS total").
		Where("company_id IN ?", companyIDs).
		Group("company_id").
		Scan(&rows).Error
	for _, rw := range rows {
		counts[rw.CompanyID] = rw.Total
	}
	return counts
}
