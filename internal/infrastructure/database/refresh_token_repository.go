package database

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"login/internal/interfaces"
)

type refreshTokenRepository struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) interfaces.RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Store(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt int64) error {
	query := `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET
			token_hash = EXCLUDED.token_hash,
			expires_at = EXCLUDED.expires_at,
			created_at = EXCLUDED.created_at`

	_, err := r.db.ExecContext(ctx, query, userID, tokenHash, expiresAt, time.Now())
	return err
}

func (r *refreshTokenRepository) GetByToken(ctx context.Context, tokenHash string) (uuid.UUID, error) {
	query := `
		SELECT user_id FROM refresh_tokens 
		WHERE token_hash = $1 AND expires_at > $2`

	var userID uuid.UUID
	err := r.db.QueryRowContext(ctx, query, tokenHash, time.Now().Unix()).Scan(&userID)
	
	if err == sql.ErrNoRows {
		return uuid.Nil, sql.ErrNoRows
	}

	return userID, err
}

func (r *refreshTokenRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1`
	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}

func (r *refreshTokenRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM refresh_tokens WHERE expires_at <= $1`
	_, err := r.db.ExecContext(ctx, query, time.Now().Unix())
	return err
}