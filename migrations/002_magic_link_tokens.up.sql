CREATE TABLE magic_link_tokens (
    token_hash TEXT PRIMARY KEY CHECK (length(token_hash) = 64),
    email TEXT NOT NULL CHECK (email = lower(btrim(email)) AND btrim(email) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    CHECK (expires_at > created_at)
);

CREATE INDEX magic_link_tokens_recent_email
    ON magic_link_tokens (email, created_at DESC);

CREATE INDEX magic_link_tokens_pending_expiry
    ON magic_link_tokens (expires_at)
    WHERE used_at IS NULL;