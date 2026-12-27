package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrRateLimited = errors.New("magic link request rate limited")

type MagicLinkStore interface {
	CreateToken(context.Context, string, string, time.Time) error
	ConsumeToken(context.Context, string) (string, error)
	InvalidateToken(context.Context, string) error
}

type MagicLinks struct {
	db *sql.DB
}

func NewMagicLinkStore(db *sql.DB) *MagicLinks { return &MagicLinks{db: db} }

func (s *MagicLinks) CreateToken(ctx context.Context, email, tokenHash string, expiresAt time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin magic link creation: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, email); err != nil {
		return fmt.Errorf("lock magic link email: %w", err)
	}
	var recentlyRequested bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (
SELECT 1 FROM magic_link_tokens WHERE email = $1 AND created_at > NOW() - INTERVAL '1 minute'
)`, email).Scan(&recentlyRequested); err != nil {
		return fmt.Errorf("check magic link cooldown: %w", err)
	}
	if recentlyRequested {
		return ErrRateLimited
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM magic_link_tokens WHERE expires_at < NOW() OR used_at IS NOT NULL`); err != nil {
		return fmt.Errorf("clean consumed magic links: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE magic_link_tokens SET used_at = NOW() WHERE email = $1 AND used_at IS NULL`, email); err != nil {
		return fmt.Errorf("invalidate previous magic links: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO magic_link_tokens (token_hash, email, expires_at) VALUES ($1, $2, $3)`, tokenHash, email, expiresAt); err != nil {
		return fmt.Errorf("store magic link token: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit magic link token: %w", err)
	}
	return nil
}

func (s *MagicLinks) ConsumeToken(ctx context.Context, tokenHash string) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin magic link consumption: %w", err)
	}
	defer tx.Rollback()

	var email string
	err = tx.QueryRowContext(ctx, `UPDATE magic_link_tokens SET used_at = NOW()
WHERE token_hash = $1 AND used_at IS NULL AND expires_at > NOW()
RETURNING email`, tokenHash).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("consume magic link token: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO magic_link_identities (email)
VALUES ($1) ON CONFLICT (email) DO NOTHING`, email); err != nil {
		return "", fmt.Errorf("register magic-link identity: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit magic link consumption: %w", err)
	}
	return email, nil
}

func (s *MagicLinks) InvalidateToken(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE magic_link_tokens SET used_at = NOW() WHERE token_hash = $1 AND used_at IS NULL`, tokenHash)
	return err
}
