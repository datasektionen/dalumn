CREATE TABLE list_member_reason_overrides (
    group_domain TEXT NOT NULL CHECK (btrim(group_domain) <> ''),
    group_id TEXT NOT NULL CHECK (btrim(group_id) <> ''),
    member_key TEXT NOT NULL CHECK (btrim(member_key) <> ''),
    reason TEXT NOT NULL CHECK (btrim(reason) <> ''),
    updated_by TEXT NOT NULL CHECK (btrim(updated_by) <> ''),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (group_domain, group_id, member_key)
);