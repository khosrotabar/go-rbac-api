package pgsqlauthsession

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

func (d *DB) Create(ctx context.Context, session *model.AuthSession) error {
	return d.conn.WithContext(ctx).Create(session).Error
}

func (d *DB) GetByID(ctx context.Context, id uuid.UUID) (*model.AuthSession, error) {
	var session model.AuthSession
	if err := d.conn.WithContext(ctx).First(&session, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &session, nil
}

func (d *DB) GetBySessionHash(ctx context.Context, sessionHash string) (*model.AuthSession, error) {
	var session model.AuthSession
	if err := d.conn.WithContext(ctx).
		Where("session_hash = ? AND deleted_at IS NULL", sessionHash).
		First(&session).Error; err != nil {
		return nil, err
	}

	return &session, nil
}

func (d *DB) ListByUserID(ctx context.Context, userID uuid.UUID, limit int, offset int) ([]model.AuthSession, int64, error) {
	var sessions []model.AuthSession
	var total int64

	query := d.conn.WithContext(ctx).Model(&model.AuthSession{}).
		Where("user_id = ? AND deleted_at IS NULL", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit, offset = normalizePagination(limit, offset)
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&sessions).Error; err != nil {
		return nil, 0, err
	}

	return sessions, total, nil
}

func (d *DB) UpdateLastUsedAt(ctx context.Context, id uuid.UUID, t time.Time) error {
	return d.conn.WithContext(ctx).Model(&model.AuthSession{}).Where("id = ?", id).Update("last_used_at", t).Error
}

func (d *DB) Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error {
	return d.conn.WithContext(ctx).Model(&model.AuthSession{}).Where("id = ?", id).Update("revoked_at", revokedAt).Error
}

func (d *DB) RevokeAllByUserID(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error {
	return d.conn.WithContext(ctx).Model(&model.AuthSession{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt).Error
}

func (d *DB) RevokeAllByUserIDExcept(ctx context.Context, userID uuid.UUID, exceptSessionID uuid.UUID, revokedAt time.Time) error {
	return d.conn.WithContext(ctx).Model(&model.AuthSession{}).
		Where("user_id = ? AND id <> ? AND revoked_at IS NULL", userID, exceptSessionID).
		Update("revoked_at", revokedAt).Error
}

func (d *DB) Replace(ctx context.Context, oldSessionID uuid.UUID, newSessionID uuid.UUID, revokedAt time.Time) error {
	return d.conn.WithContext(ctx).Model(&model.AuthSession{}).
		Where("id = ?", oldSessionID).
		Updates(map[string]any{
			"revoked_at":             revokedAt,
			"replaced_by_session_id": newSessionID,
		}).Error
}

func normalizePagination(limit int, offset int) (int, int) {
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
