package pgsqlserviceclient

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"gorm.io/gorm"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

func (d *DB) Create(ctx context.Context, client *model.ServiceClient) error {
	return d.conn.WithContext(ctx).Create(client).Error
}

func (d *DB) GetByID(ctx context.Context, id uuid.UUID) (*model.ServiceClient, error) {
	var client model.ServiceClient
	if err := d.conn.WithContext(ctx).First(&client, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &client, nil
}

func (d *DB) GetByName(ctx context.Context, name string) (*model.ServiceClient, error) {
	var client model.ServiceClient
	if err := d.conn.WithContext(ctx).Where("name = ?", name).First(&client).Error; err != nil {
		return nil, err
	}

	return &client, nil
}

func (d *DB) GetByKeyPrefix(ctx context.Context, prefix string) (*model.ServiceClient, error) {
	var client model.ServiceClient
	if err := d.conn.WithContext(ctx).Where("key_prefix = ?", prefix).First(&client).Error; err != nil {
		return nil, err
	}

	return &client, nil
}

func (d *DB) List(ctx context.Context, filter ServiceClientFilter) ([]model.ServiceClient, int64, error) {
	var clients []model.ServiceClient
	var total int64

	query := d.conn.WithContext(ctx).Model(&model.ServiceClient{})
	query = applyServiceClientFilter(query, filter)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit, offset := normalizePagination(filter.Limit, filter.Offset)
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&clients).Error; err != nil {
		return nil, 0, err
	}

	return clients, total, nil
}

func (d *DB) Update(ctx context.Context, client *model.ServiceClient) error {
	return d.conn.WithContext(ctx).Save(client).Error
}

func (d *DB) Delete(ctx context.Context, id uuid.UUID) error {
	return d.conn.WithContext(ctx).Delete(&model.ServiceClient{}, "id = ?", id).Error
}

func (d *DB) UpdateLastUsedAt(ctx context.Context, id uuid.UUID, t time.Time) error {
	return d.conn.WithContext(ctx).Model(&model.ServiceClient{}).Where("id = ?", id).Update("last_used_at", t).Error
}

func applyServiceClientFilter(query *gorm.DB, filter ServiceClientFilter) *gorm.DB {
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where(
			"name ILIKE ? OR display_name ILIKE ? OR description ILIKE ?",
			search,
			search,
			search,
		)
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
