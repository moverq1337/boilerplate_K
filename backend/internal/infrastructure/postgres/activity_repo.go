package postgres

import (
	"context"

	"github.com/crm-boilerplate/backend/internal/domain"
	"gorm.io/gorm"
)

type ActivityRepository struct {
	db *gorm.DB
}

func NewActivityRepository(db *gorm.DB) *ActivityRepository {
	return &ActivityRepository{db: db}
}

func (r *ActivityRepository) Create(ctx context.Context, a *domain.Activity) error {
	model := ActivityModel{
		ID:         a.ID,
		Type:       string(a.Type),
		EntityType: string(a.EntityType),
		EntityID:   a.EntityID,
		Title:      a.Title,
		Body:       a.Body,
		AuthorID:   a.AuthorID,
		CreatedAt:  a.CreatedAt,
	}
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return err
	}
	var author UserModel
	if err := r.db.WithContext(ctx).Select("full_name").First(&author, "id = ?", a.AuthorID).Error; err == nil {
		a.AuthorName = author.FullName
	}
	return nil
}

func (r *ActivityRepository) List(ctx context.Context, filter domain.ActivityFilter) (domain.PageResult[domain.Activity], error) {
	filter.Normalize()
	q := r.db.WithContext(ctx).Model(&ActivityModel{})

	if filter.EntityType != nil {
		q = q.Where("entity_type = ?", string(*filter.EntityType))
	}
	if filter.EntityID != nil {
		q = q.Where("entity_id = ?", *filter.EntityID)
	}
	if filter.Type != nil {
		q = q.Where("type = ?", string(*filter.Type))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return domain.PageResult[domain.Activity]{}, err
	}

	var models []ActivityModel
	if err := q.Preload("Author").Order("created_at DESC").Offset(filter.Offset()).Limit(filter.PageSize).Find(&models).Error; err != nil {
		return domain.PageResult[domain.Activity]{}, err
	}

	items := make([]domain.Activity, 0, len(models))
	for _, m := range models {
		items = append(items, m.ToDomain())
	}
	return domain.NewPageResult(items, total, filter.Pagination), nil
}
