package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	model := userModelFromDomain(user)
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.ErrConflict
		}
		return err
	}
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var model UserModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	u := model.ToDomain()
	return &u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var model UserModel
	if err := r.db.WithContext(ctx).First(&model, "LOWER(email) = ?", strings.ToLower(email)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	u := model.ToDomain()
	return &u, nil
}

func (r *UserRepository) List(ctx context.Context, p domain.Pagination) (domain.PageResult[domain.User], error) {
	p.Normalize()
	q := r.db.WithContext(ctx).Model(&UserModel{})
	if search := strings.TrimSpace(p.Search); search != "" {
		like := "%" + search + "%"
		q = q.Where("full_name ILIKE ? OR email ILIKE ?", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return domain.PageResult[domain.User]{}, err
	}

	var models []UserModel
	if err := q.Order("created_at ASC").Offset(p.Offset()).Limit(p.PageSize).Find(&models).Error; err != nil {
		return domain.PageResult[domain.User]{}, err
	}

	items := make([]domain.User, 0, len(models))
	for _, m := range models {
		items = append(items, m.ToDomain())
	}
	return domain.NewPageResult(items, total, p), nil
}

func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	model := userModelFromDomain(user)
	res := r.db.WithContext(ctx).Model(&UserModel{}).Where("id = ?", user.ID).Updates(map[string]any{
		"full_name":  model.FullName,
		"role":       model.Role,
		"is_active":  model.IsActive,
		"updated_at": model.UpdatedAt,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&UserModel{}).Count(&count).Error
	return count, err
}
