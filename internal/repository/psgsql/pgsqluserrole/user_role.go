package pgsqluserrole

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
)

func (d *DB) Create(ctx context.Context, userRole *model.UserRole) error {
	return d.conn.WithContext(ctx).Create(userRole).Error
}

func (d *DB) GetByID(ctx context.Context, id uuid.UUID) (*model.UserRole, error) {
	var userRole model.UserRole
	if err := d.conn.WithContext(ctx).First(&userRole, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &userRole, nil
}

func (d *DB) GetByUserAndRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (*model.UserRole, error) {
	var userRole model.UserRole
	if err := d.conn.WithContext(ctx).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		First(&userRole).Error; err != nil {
		return nil, err
	}

	return &userRole, nil
}

func (d *DB) ListByUserID(ctx context.Context, userID uuid.UUID) ([]model.UserRole, error) {
	var userRoles []model.UserRole
	if err := d.conn.WithContext(ctx).
		Where("user_id = ? AND is_active = ? AND (expires_at IS NULL OR expires_at > NOW())", userID, true).
		Order("created_at DESC").
		Find(&userRoles).Error; err != nil {
		return nil, err
	}

	return userRoles, nil
}

func (d *DB) ListByRoleID(ctx context.Context, roleID uuid.UUID) ([]model.UserRole, error) {
	var userRoles []model.UserRole
	if err := d.conn.WithContext(ctx).
		Where("role_id = ? AND is_active = ?", roleID, true).
		Order("created_at DESC").
		Find(&userRoles).Error; err != nil {
		return nil, err
	}

	return userRoles, nil
}

func (d *DB) DeleteByUserAndRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) error {
	return d.conn.WithContext(ctx).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		Delete(&model.UserRole{}).Error
}

func (d *DB) Delete(ctx context.Context, id uuid.UUID) error {
	return d.conn.WithContext(ctx).Delete(&model.UserRole{}, "id = ?", id).Error
}
