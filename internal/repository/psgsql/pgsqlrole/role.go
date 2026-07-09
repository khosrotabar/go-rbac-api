package pgsqlrole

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

func (d *DB) Create(ctx context.Context, role *model.Role) error {
	return d.conn.WithContext(ctx).Create(role).Error
}

func (d *DB) GetByID(ctx context.Context, id uuid.UUID) (*model.Role, error) {
	var role model.Role
	if err := d.conn.WithContext(ctx).First(&role, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &role, nil
}

func (d *DB) GetByName(ctx context.Context, service string, name string) (*model.Role, error) {
	var role model.Role
	if err := d.conn.WithContext(ctx).Where("service = ? AND name = ?", service, name).First(&role).Error; err != nil {
		return nil, err
	}

	return &role, nil
}

func (d *DB) List(ctx context.Context, filter RoleFilter) ([]model.Role, int64, error) {
	var roles []model.Role
	var total int64

	query := d.conn.WithContext(ctx).Model(&model.Role{})
	query = applyRoleFilter(query, filter)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit, offset := normalizePagination(filter.Limit, filter.Offset)
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&roles).Error; err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}

func (d *DB) Update(ctx context.Context, role *model.Role) error {
	return d.conn.WithContext(ctx).Save(role).Error
}

func (d *DB) Delete(ctx context.Context, id uuid.UUID) error {
	return d.conn.WithContext(ctx).Delete(&model.Role{}, "id = ?", id).Error
}

func applyRoleFilter(query *gorm.DB, filter RoleFilter) *gorm.DB {
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where(
			"name ILIKE ? OR display_name ILIKE ? OR description ILIKE ?",
			search,
			search,
			search,
		)
	}
	if filter.Service != "" {
		query = query.Where("service = ?", filter.Service)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.IsSystem != nil {
		query = query.Where("is_system = ?", *filter.IsSystem)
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
