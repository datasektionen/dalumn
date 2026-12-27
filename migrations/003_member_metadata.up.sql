CREATE TABLE magic_link_identities (
    email TEXT PRIMARY KEY CHECK (email = lower(btrim(email)) AND btrim(email) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE list_member_metadata (
    group_domain TEXT NOT NULL CHECK (btrim(group_domain) <> ''),
    group_id TEXT NOT NULL CHECK (btrim(group_id) <> ''),
    email TEXT NOT NULL CHECK (email = lower(btrim(email)) AND btrim(email) <> ''),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    reason TEXT NOT NULL CHECK (btrim(reason) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (group_domain, group_id, email)
);