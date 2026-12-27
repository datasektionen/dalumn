package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/datasektionen/dalumn/internal/model"
	"github.com/lib/pq"
)

// MaxNotificationAttempts is how many times a decision email is tried before
// it is left unsent in the outbox.
const MaxNotificationAttempts = 10

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)

type RequestStore interface {
	Create(context.Context, model.Request) (model.Request, error)
	Get(context.Context, int64) (model.Request, error)
	PendingForUser(context.Context, string, string, string) (model.Request, error)
	PendingForList(context.Context, string, string) ([]model.Request, error)
	ApprovedForList(context.Context, string, string) ([]model.Request, error)
	UpdateApprovedMotivation(context.Context, string, string, string, string) (bool, error)
	UpdateMotivation(context.Context, int64, string, string) (model.Request, error)
	Cancel(context.Context, int64, string) (model.Request, error)
	Decide(context.Context, int64, string, string, string, model.Notification) (model.Request, error)
	PendingNotifications(context.Context, int) ([]model.Notification, error)
	MarkNotificationSent(context.Context, int64) error
	RetryNotification(context.Context, int64, time.Time, string) error
}

type Requests struct {
	db *sql.DB
}

func NewRequestStore(db *sql.DB) *Requests { return &Requests{db: db} }

const requestColumns = `id, username, group_domain, group_id, motivation, status,
created_at, updated_at, decided_at, decided_by, denial_reason, canceled_at`

func (s *Requests) Create(ctx context.Context, request model.Request) (model.Request, error) {
	query := `INSERT INTO join_requests (username, group_domain, group_id, motivation, status)
VALUES ($1, $2, $3, $4, 'pending') RETURNING ` + requestColumns
	created, err := scanRequest(s.db.QueryRowContext(ctx, query, request.Username, request.GroupDomain, request.GroupID, request.Motivation))
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return model.Request{}, ErrConflict
		}
		return model.Request{}, fmt.Errorf("create join request: %w", err)
	}
	return created, nil
}

func (s *Requests) Get(ctx context.Context, id int64) (model.Request, error) {
	request, err := scanRequest(s.db.QueryRowContext(ctx, `SELECT `+requestColumns+` FROM join_requests WHERE id = $1`, id))
	return request, translateNotFound(err)
}

func (s *Requests) PendingForUser(ctx context.Context, username, domain, groupID string) (model.Request, error) {
	request, err := scanRequest(s.db.QueryRowContext(ctx, `SELECT `+requestColumns+` FROM join_requests
WHERE username = $1 AND group_domain = $2 AND group_id = $3 AND status = 'pending'`, username, domain, groupID))
	return request, translateNotFound(err)
}

func (s *Requests) PendingForList(ctx context.Context, domain, groupID string) ([]model.Request, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+requestColumns+` FROM join_requests
WHERE group_domain = $1 AND group_id = $2 AND status = 'pending' ORDER BY created_at`, domain, groupID)
	if err != nil {
		return nil, fmt.Errorf("list pending requests: %w", err)
	}
	defer rows.Close()
	var requests []model.Request
	for rows.Next() {
		request, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, rows.Err()
}

func (s *Requests) ApprovedForList(ctx context.Context, domain, groupID string) ([]model.Request, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+requestColumns+` FROM join_requests
WHERE group_domain = $1 AND group_id = $2 AND status = 'approved'
ORDER BY decided_at DESC, id DESC`, domain, groupID)
	if err != nil {
		return nil, fmt.Errorf("list approved requests: %w", err)
	}
	defer rows.Close()
	var requests []model.Request
	for rows.Next() {
		request, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, rows.Err()
}

func (s *Requests) UpdateApprovedMotivation(ctx context.Context, domain, groupID, username, motivation string) (bool, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `UPDATE join_requests
SET motivation = $4, updated_at = NOW()
WHERE id = (
    SELECT id FROM join_requests
    WHERE group_domain = $1 AND group_id = $2 AND username = $3 AND status = 'approved'
    ORDER BY decided_at DESC, id DESC
    LIMIT 1
)
RETURNING id`, domain, groupID, username, motivation).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("update approved request motivation: %w", err)
	}
	return true, nil
}

func (s *Requests) UpdateMotivation(ctx context.Context, id int64, username, motivation string) (model.Request, error) {
	query := `UPDATE join_requests SET motivation = $3, updated_at = NOW()
WHERE id = $1 AND username = $2 AND status = 'pending' RETURNING ` + requestColumns
	request, err := scanRequest(s.db.QueryRowContext(ctx, query, id, username, motivation))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Request{}, requestOwnerOrConflict(ctx, s.db, id, username)
	}
	return request, err
}

func (s *Requests) Cancel(ctx context.Context, id int64, username string) (model.Request, error) {
	query := `UPDATE join_requests SET status = 'canceled', canceled_at = NOW(), updated_at = NOW()
WHERE id = $1 AND username = $2 AND status = 'pending' RETURNING ` + requestColumns
	request, err := scanRequest(s.db.QueryRowContext(ctx, query, id, username))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Request{}, requestOwnerOrConflict(ctx, s.db, id, username)
	}
	return request, err
}

func (s *Requests) Decide(ctx context.Context, id int64, actor, status, reason string, notification model.Notification) (model.Request, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Request{}, fmt.Errorf("begin request decision: %w", err)
	}
	defer tx.Rollback()
	query := `UPDATE join_requests SET status = $3, decided_at = NOW(), decided_by = $2,
denial_reason = NULLIF($4, ''), updated_at = NOW()
WHERE id = $1 AND status = 'pending' RETURNING ` + requestColumns
	request, err := scanRequest(tx.QueryRowContext(ctx, query, id, actor, status, reason))
	if errors.Is(err, sql.ErrNoRows) {
		var exists bool
		if checkErr := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM join_requests WHERE id = $1)`, id).Scan(&exists); checkErr != nil {
			return model.Request{}, checkErr
		}
		if !exists {
			return model.Request{}, ErrNotFound
		}
		return model.Request{}, ErrConflict
	}
	if err != nil {
		return model.Request{}, fmt.Errorf("decide join request: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO notification_outbox
(request_id, recipient, subject, body, attempts, next_attempt_at)
VALUES ($1, $2, $3, $4, 0, NOW())`, id, notification.To, notification.Subject, notification.Body); err != nil {
		return model.Request{}, fmt.Errorf("queue decision notification: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return model.Request{}, fmt.Errorf("commit request decision: %w", err)
	}
	return request, nil
}

func (s *Requests) PendingNotifications(ctx context.Context, limit int) ([]model.Notification, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT request_id, recipient, subject, body, attempts FROM notification_outbox
WHERE sent_at IS NULL AND next_attempt_at <= NOW() AND attempts < $2 ORDER BY id LIMIT $1`, limit, MaxNotificationAttempts)
	if err != nil {
		return nil, fmt.Errorf("load pending notifications: %w", err)
	}
	defer rows.Close()
	var notifications []model.Notification
	for rows.Next() {
		var notification model.Notification
		if err := rows.Scan(&notification.RequestID, &notification.To, &notification.Subject, &notification.Body, &notification.Attempts); err != nil {
			return nil, err
		}
		notifications = append(notifications, notification)
	}
	return notifications, rows.Err()
}

func (s *Requests) MarkNotificationSent(ctx context.Context, requestID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE notification_outbox SET sent_at = NOW(), last_error = NULL WHERE request_id = $1`, requestID)
	return err
}

func (s *Requests) RetryNotification(ctx context.Context, requestID int64, next time.Time, message string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE notification_outbox SET attempts = attempts + 1, next_attempt_at = $2, last_error = $3 WHERE request_id = $1`, requestID, next, message)
	return err
}

type rowScanner interface {
	Scan(...any) error
}

func scanRequest(row rowScanner) (model.Request, error) {
	var request model.Request
	var decidedAt, canceledAt sql.NullTime
	var decidedBy, denialReason sql.NullString
	err := row.Scan(&request.ID, &request.Username, &request.GroupDomain, &request.GroupID, &request.Motivation,
		&request.Status, &request.CreatedAt, &request.UpdatedAt, &decidedAt, &decidedBy, &denialReason, &canceledAt)
	if err != nil {
		return model.Request{}, err
	}
	if strings.HasPrefix(request.Username, "email:") {
		request.Email = strings.TrimPrefix(request.Username, "email:")
	}
	if decidedAt.Valid {
		request.DecidedAt = &decidedAt.Time
	}
	if decidedBy.Valid {
		request.DecidedBy = decidedBy.String
	}
	if denialReason.Valid {
		request.DenialReason = denialReason.String
	}
	if canceledAt.Valid {
		request.CanceledAt = &canceledAt.Time
	}
	return request, nil
}

func translateNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func requestOwnerOrConflict(ctx context.Context, db *sql.DB, id int64, username string) error {
	var owner string
	err := db.QueryRowContext(ctx, `SELECT username FROM join_requests WHERE id = $1`, id).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if owner != username {
		return ErrNotFound
	}
	return ErrConflict
}
