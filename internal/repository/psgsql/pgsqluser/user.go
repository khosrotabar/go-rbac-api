package pgsqluser

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"gorm.io/gorm"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

func (d *DB) Create(ctx context.Context, user *model.User) error {
	return d.conn.WithContext(ctx).Create(user).Error
}

func (d *DB) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	if err := d.conn.WithContext(ctx).First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (d *DB) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	if err := d.conn.WithContext(ctx).Where("email = ? AND deleted_at IS NULL", email).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (d *DB) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	if err := d.conn.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (d *DB) GetByExternalSubject(ctx context.Context, identityProvider string, subject string) (*model.User, error) {
	var user model.User
	if err := d.conn.WithContext(ctx).
		Where("identity_provider = ? AND external_subject = ? AND deleted_at IS NULL", identityProvider, subject).
		First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (d *DB) List(ctx context.Context, filter UserFilter) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := d.conn.WithContext(ctx).Model(&model.User{})
	query = applyUserFilter(query, filter)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit, offset := normalizePagination(filter.Limit, filter.Offset)
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (d *DB) Update(ctx context.Context, user *model.User) error {
	return d.conn.WithContext(ctx).Save(user).Error
}

func (d *DB) Delete(ctx context.Context, id uuid.UUID) error {
	return d.conn.WithContext(ctx).Delete(&model.User{}, "id = ?", id).Error
}

func applyUserFilter(query *gorm.DB, filter UserFilter) *gorm.DB {
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where(
			"email ILIKE ? OR username ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?",
			search,
			search,
			search,
			search,
		)
	}
	if filter.Email != "" {
		query = query.Where("email = ?", filter.Email)
	}
	if filter.Username != "" {
		query = query.Where("username = ?", filter.Username)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	return query
}

func normalizePagination(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if offset < 0 {
		offset = 0
	}

	return limit, offset
}
