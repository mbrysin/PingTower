package repo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRefreshTokenInvalid = errors.New("invalid refresh token")

type RefreshTokens struct {
	db  *pgxpool.Pool
	log *slog.Logger
}

func NewRefreshTokens(db *pgxpool.Pool, log *slog.Logger) *RefreshTokens {
	return &RefreshTokens{
		db:  db,
		log: log.With("repo", "refresh_tokens"),
	}
}

func (r *RefreshTokens) Create(
	ctx context.Context,
	userID int,
	tokenHash []byte,
	expiresAt time.Time,
) error {
	const q = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`

	if _, err := r.db.Exec(ctx, q, userID, tokenHash, expiresAt); err != nil {
		r.log.ErrorContext(ctx, "create refresh token failed", "user_id", userID, "err", err)
		return fmt.Errorf("create refresh token: %w", err)
	}

	return nil
}

func (r *RefreshTokens) Rotate(
	ctx context.Context,
	oldHash []byte,
	newHash []byte,
	expiresAt time.Time,
) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin refresh rotation: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	const consumeQuery = `
		UPDATE refresh_tokens
		SET revoked_at = now()
		WHERE token_hash = $1
		  AND revoked_at IS NULL
		  AND expires_at > now()
		RETURNING user_id
	`

	var userID int
	err = tx.QueryRow(ctx, consumeQuery, oldHash).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrRefreshTokenInvalid
	}
	if err != nil {
		return 0, fmt.Errorf("consume refresh token: %w", err)
	}

	const insertQuery = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`

	if _, err := tx.Exec(ctx, insertQuery, userID, newHash, expiresAt); err != nil {
		return 0, fmt.Errorf("store rotated refresh token: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit refresh rotation: %w", err)
	}

	return userID, nil
}

func (r *RefreshTokens) Revoke(ctx context.Context, tokenHash []byte) error {
	const q = `
		UPDATE refresh_tokens
		SET revoked_at = now()
		WHERE token_hash = $1
		  AND revoked_at IS NULL
	`

	if _, err := r.db.Exec(ctx, q, tokenHash); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
}
