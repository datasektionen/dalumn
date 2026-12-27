CREATE TABLE join_requests (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL CHECK (btrim(username) <> ''),
    group_domain TEXT NOT NULL CHECK (btrim(group_domain) <> ''),
    group_id TEXT NOT NULL CHECK (btrim(group_id) <> ''),
    motivation TEXT NOT NULL CHECK (btrim(motivation) <> ''),
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'denied', 'canceled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    decided_at TIMESTAMPTZ,
    decided_by TEXT,
    denial_reason TEXT,
    canceled_at TIMESTAMPTZ,
    CHECK (
        (status = 'pending' AND decided_at IS NULL AND decided_by IS NULL AND denial_reason IS NULL AND canceled_at IS NULL)
        OR (status = 'approved' AND decided_at IS NOT NULL AND decided_by IS NOT NULL AND denial_reason IS NULL AND canceled_at IS NULL)
        OR (status = 'denied' AND decided_at IS NOT NULL AND decided_by IS NOT NULL AND denial_reason IS NOT NULL AND btrim(denial_reason) <> '' AND canceled_at IS NULL)
        OR (status = 'canceled' AND decided_at IS NULL AND decided_by IS NULL AND denial_reason IS NULL AND canceled_at IS NOT NULL)
    )
);

CREATE UNIQUE INDEX join_requests_one_pending_per_user_list
    ON join_requests (username, group_domain, group_id)
    WHERE status = 'pending';

CREATE INDEX join_requests_pending_by_list
    ON join_requests (group_domain, group_id, created_at)
    WHERE status = 'pending';

CREATE TABLE notification_outbox (
    id BIGSERIAL PRIMARY KEY,
    request_id BIGINT NOT NULL UNIQUE REFERENCES join_requests (id) ON DELETE CASCADE,
    recipient TEXT NOT NULL CHECK (btrim(recipient) <> ''),
    subject TEXT NOT NULL CHECK (btrim(subject) <> ''),
    body TEXT NOT NULL CHECK (btrim(body) <> ''),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMPTZ,
    last_error TEXT,
    CHECK (sent_at IS NULL OR last_error IS NULL)
);

CREATE INDEX notification_outbox_pending_by_time
    ON notification_outbox (next_attempt_at, id)
    WHERE sent_at IS NULL;