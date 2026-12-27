WITH latest_approved AS (
    SELECT DISTINCT ON (group_domain, group_id, username)
        id, group_domain, group_id, username
    FROM join_requests
    WHERE status = 'approved'
    ORDER BY group_domain, group_id, username, decided_at DESC, id DESC
)
UPDATE join_requests AS request
SET motivation = override.reason,
    updated_at = NOW()
FROM list_member_reason_overrides AS override
JOIN latest_approved AS approved
  ON approved.group_domain = override.group_domain
 AND approved.group_id = override.group_id
 AND approved.username = override.member_key
WHERE request.id = approved.id;

UPDATE list_member_metadata AS metadata
SET reason = override.reason,
        updated_at = NOW()
FROM list_member_reason_overrides AS override
WHERE metadata.group_domain = override.group_domain
    AND metadata.group_id = override.group_id
    AND 'email:' || metadata.email = override.member_key;

DROP TABLE list_member_reason_overrides;