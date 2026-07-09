package pgsqlrolepermission

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
)

func (d *DB) Create(ctx context.Context, rolePermission *model.RolePermission) error {
	return d.conn.WithContext(ctx).Create(rolePermission).Error
}

func (d *DB) GetByID(ctx context.Context, id uuid.UUID) (*model.RolePermission, error) {
	var rolePermission model.RolePermission
	if err := d.conn.WithContext(ctx).First(&rolePermission, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &rolePermission, nil
}

func (d *DB) GetByRoleAndPermission(ctx context.Context, roleID uuid.UUID, permissionID uuid.UUID) (*model.RolePermission, error) {
	var rolePermission model.RolePermission
	if err := d.conn.WithContext(ctx).
		Where("role_id = ? AND permission_id = ?", roleID, permissionID).
		First(&rolePermission).Error; err != nil {
		return nil, err
	}

	return &rolePermission, nil
}

func (d *DB) ListByRoleID(ctx context.Context, roleID uuid.UUID) ([]model.RolePermission, error) {
	var rolePermissions []model.RolePermission
	if err := d.conn.WithContext(ctx).
		Where("role_id = ? AND is_active = ?", roleID, true).
		Order("created_at DESC").
		Find(&rolePermissions).Error; err != nil {
		return nil, err
	}

	return rolePermissions, nil
}

func (d *DB) ListByPermissionID(ctx context.Context, permissionID uuid.UUID) ([]model.RolePermission, error) {
	var rolePermissions []model.RolePermission
	if err := d.conn.WithContext(ctx).
		Where("permission_id = ? AND is_active = ?", permissionID, true).
		Order("created_at DESC").
		Find(&rolePermissions).Error; err != nil {
		return nil, err
	}

	return rolePermissions, nil
}

func (d *DB) DeleteByRoleAndPermission(ctx context.Context, roleID uuid.UUID, permissionID uuid.UUID) error {
	return d.conn.WithContext(ctx).
		Where("role_id = ? AND permission_id = ?", roleID, permissionID).
		Delete(&model.RolePermission{}).Error
}

func (d *DB) Delete(ctx context.Context, id uuid.UUID) error {
	return d.conn.WithContext(ctx).Delete(&model.RolePermission{}, "id = ?", id).Error
}
