package pgsqlpermission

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

func (d *DB) Create(ctx context.Context, permission *model.Permission) error {
	return d.conn.WithContext(ctx).Create(permission).Error
}

func (d *DB) GetByID(ctx context.Context, id uuid.UUID) (*model.Permission, error) {
	var permission model.Permission
	if err := d.conn.WithContext(ctx).First(&permission, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &permission, nil
}

func (d *DB) GetByName(ctx context.Context, name string) (*model.Permission, error) {
	var permission model.Permission
	if err := d.conn.WithContext(ctx).Where("name = ?", name).First(&permission).Error; err != nil {
		return nil, err
	}

	return &permission, nil
}

func (d *DB) GetByParts(ctx context.Context, service string, resource string, action string) (*model.Permission, error) {
	var permission model.Permission
	if err := d.conn.WithContext(ctx).
		Where("service = ? AND resource = ? AND action = ?", service, resource, action).
		First(&permission).Error; err != nil {
		return nil, err
	}

	return &permission, nil
}

func (d *DB) List(ctx context.Context, filter PermissionFilter) ([]model.Permission, int64, error) {
	var permissions []model.Permission
	var total int64

	query := d.conn.WithContext(ctx).Model(&model.Permission{})
	query = applyPermissionFilter(query, filter)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit, offset := normalizePagination(filter.Limit, filter.Offset)
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&permissions).Error; err != nil {
		return nil, 0, err
	}

	return permissions, total, nil
}

func (d *DB) Update(ctx context.Context, permission *model.Permission) error {
	return d.conn.WithContext(ctx).Save(permission).Error
}

func (d *DB) Delete(ctx context.Context, id uuid.UUID) error {
	return d.conn.WithContext(ctx).Delete(&model.Permission{}, "id = ?", id).Error
}

func applyPermissionFilter(query *gorm.DB, filter PermissionFilter) *gorm.DB {
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where(
			"name ILIKE ? OR display_name ILIKE ? OR description ILIKE ? OR resource ILIKE ? OR action ILIKE ?",
			search,
			search,
			search,
			search,
			search,
		)
	}
	if filter.Service != "" {
		query = query.Where("service = ?", filter.Service)
	}
	if filter.Resource != "" {
		query = query.Where("resource = ?", filter.Resource)
	}
	if filter.Action != "" {
		query = query.Where("action = ?", filter.Action)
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
