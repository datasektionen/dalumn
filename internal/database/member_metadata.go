package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type EmailMemberMetadata struct {
	Name   string
	Reason string
}

type MemberStore interface {
	MagicLinkEmails(context.Context) (map[string]struct{}, error)
	EmailMetadata(context.Context, string, string) (map[string]EmailMemberMetadata, error)
	CanEditReason(context.Context, string, string, string) (bool, error)
	SetEmailMetadata(context.Context, string, string, string, string, string) error
	SetEmailReason(context.Context, string, string, string, string) error
}

type Members struct {
	db *sql.DB
}

func NewMemberStore(db *sql.DB) *Members { return &Members{db: db} }

func (s *Members) MagicLinkEmails(ctx context.Context) (map[string]struct{}, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT email FROM magic_link_identities`)
	if err != nil {
		return nil, fmt.Errorf("load magic-link identities: %w", err)
	}
	defer rows.Close()
	identities := make(map[string]struct{})
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, err
		}
		identities[email] = struct{}{}
	}
	return identities, rows.Err()
}

func (s *Members) EmailMetadata(ctx context.Context, domain, groupID string) (map[string]EmailMemberMetadata, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT email, name, reason FROM list_member_metadata
WHERE group_domain = $1 AND group_id = $2`, domain, groupID)
	if err != nil {
		return nil, fmt.Errorf("load email member metadata: %w", err)
	}
	defer rows.Close()
	metadata := make(map[string]EmailMemberMetadata)
	for rows.Next() {
		var email string
		var value EmailMemberMetadata
		if err := rows.Scan(&email, &value.Name, &value.Reason); err != nil {
			return nil, err
		}
		metadata[email] = value
	}
	return metadata, rows.Err()
}

func (s *Members) CanEditReason(ctx context.Context, domain, groupID, memberKey string) (bool, error) {
	var allowed bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS (
    SELECT 1 FROM join_requests
    WHERE group_domain = $1 AND group_id = $2 AND username = $3 AND status = 'approved'
    UNION ALL
    SELECT 1 FROM list_member_metadata
    WHERE group_domain = $1 AND group_id = $2 AND 'email:' || email = $3 AND btrim(reason) <> ''
)`, domain, groupID, memberKey).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("check member reason edit eligibility: %w", err)
	}
	return allowed, nil
}

func (s *Members) SetEmailMetadata(ctx context.Context, domain, groupID, email, name, reason string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO list_member_metadata
(group_domain, group_id, email, name, reason)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (group_domain, group_id, email) DO UPDATE
SET name = EXCLUDED.name, reason = EXCLUDED.reason, updated_at = NOW()`,
		domain, groupID, strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(name), strings.TrimSpace(reason))
	if err != nil {
		return fmt.Errorf("save email member metadata: %w", err)
	}
	return nil
}

func (s *Members) SetEmailReason(ctx context.Context, domain, groupID, email, reason string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE list_member_metadata SET reason = $4, updated_at = NOW()
WHERE group_domain = $1 AND group_id = $2 AND email = $3`,
		domain, groupID, strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(reason))
	if err != nil {
		return fmt.Errorf("save email member reason: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return err
	} else if count == 0 {
		return ErrNotFound
	}
	return nil
}
