package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DealRepository struct {
	db *gorm.DB
}

func NewDealRepository(db *gorm.DB) *DealRepository {
	return &DealRepository{db: db}
}

func (r *DealRepository) ListStages(ctx context.Context) ([]domain.PipelineStage, error) {
	var models []PipelineStageModel
	if err := r.db.WithContext(ctx).Order("position ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	stages := make([]domain.PipelineStage, 0, len(models))
	for _, m := range models {
		stages = append(stages, m.ToDomain())
	}
	return stages, nil
}

func (r *DealRepository) GetStageByID(ctx context.Context, id uuid.UUID) (*domain.PipelineStage, error) {
	var model PipelineStageModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	s := model.ToDomain()
	return &s, nil
}

func (r *DealRepository) Create(ctx context.Context, d *domain.Deal) error {
	model := DealModel{
		ID:                d.ID,
		Title:             d.Title,
		Amount:            d.Amount,
		Currency:          d.Currency,
		StageID:           d.StageID,
		Status:            string(d.Status),
		Probability:       d.Probability,
		ExpectedCloseDate: d.ExpectedCloseDate,
		CompanyID:         d.CompanyID,
		ContactID:         d.ContactID,
		OwnerID:           d.OwnerID,
		Position:          d.Position,
		Description:       d.Description,
		CreatedAt:         d.CreatedAt,
		UpdatedAt:         d.UpdatedAt,
	}
	return r.db.WithContext(ctx).Create(&model).Error
}

func (r *DealRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Deal, error) {
	var model DealModel
	if err := r.db.WithContext(ctx).
		Preload("Stage").
		Preload("Company").
		Preload("Contact").
		Preload("Owner").
		First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	deal := model.ToDomain()
	return &deal, nil
}

func (r *DealRepository) List(ctx context.Context, filter domain.DealFilter) (domain.PageResult[domain.Deal], error) {
	filter.Normalize()
	q := r.db.WithContext(ctx).Model(&DealModel{})

	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		q = q.Where("title ILIKE ? OR description ILIKE ?", like, like)
	}
	if filter.StageID != nil {
		q = q.Where("stage_id = ?", *filter.StageID)
	}
	if filter.Status != nil {
		q = q.Where("status = ?", string(*filter.Status))
	}
	if filter.OwnerID != nil {
		q = q.Where("owner_id = ?", *filter.OwnerID)
	}
	if filter.CompanyID != nil {
		q = q.Where("company_id = ?", *filter.CompanyID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return domain.PageResult[domain.Deal]{}, err
	}

	var models []DealModel
	if err := q.
		Preload("Stage").
		Preload("Company").
		Preload("Contact").
		Preload("Owner").
		Order("position ASC, updated_at DESC").
		Offset(filter.Offset()).
		Limit(filter.PageSize).
		Find(&models).Error; err != nil {
		return domain.PageResult[domain.Deal]{}, err
	}

	items := make([]domain.Deal, 0, len(models))
	for _, m := range models {
		items = append(items, m.ToDomain())
	}
	return domain.NewPageResult(items, total, filter.Pagination), nil
}

func (r *DealRepository) Update(ctx context.Context, d *domain.Deal) error {
	res := r.db.WithContext(ctx).Model(&DealModel{}).Where("id = ?", d.ID).Updates(map[string]any{
		"title":               d.Title,
		"amount":              d.Amount,
		"currency":            d.Currency,
		"stage_id":            d.StageID,
		"status":              string(d.Status),
		"probability":         d.Probability,
		"expected_close_date": d.ExpectedCloseDate,
		"company_id":          d.CompanyID,
		"contact_id":          d.ContactID,
		"owner_id":            d.OwnerID,
		"position":            d.Position,
		"description":         d.Description,
		"updated_at":          d.UpdatedAt,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *DealRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&DealModel{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
