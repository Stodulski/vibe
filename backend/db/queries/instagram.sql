-- name: UpsertInstagramConnection :exec
-- Connecting again (another account, or the same one after a reconnect)
-- replaces the row and clears needs_reconnect. Another account than the stored
-- one also turns both story switches off, in the same statement: the owner
-- turned them on for the account that was there. The CTE reads the row as it
-- was before the upsert.
WITH stories_off AS (
    UPDATE instagram_story_settings
    SET daily_enabled = false, freed_enabled = false
    WHERE complex_id = sqlc.arg(complex_id)::uuid
      AND (daily_enabled OR freed_enabled)
      AND EXISTS (
          SELECT 1 FROM instagram_connections ic
          WHERE ic.complex_id = sqlc.arg(complex_id)::uuid
            AND ic.instagram_user_id <> sqlc.arg(instagram_user_id)::text
      )
)
INSERT INTO instagram_connections (
    complex_id, instagram_user_id, app_scoped_user_id, username, account_type, access_token,
    expires_at, connected_at, refreshed_at, needs_reconnect
) VALUES (
    sqlc.arg(complex_id)::uuid, sqlc.arg(instagram_user_id)::text, sqlc.narg(app_scoped_user_id)::text, sqlc.arg(username)::text,
    sqlc.arg(account_type)::text, sqlc.arg(access_token)::text, sqlc.arg(expires_at)::timestamptz,
    sqlc.arg(connected_at)::timestamptz, sqlc.arg(connected_at)::timestamptz, false
)
ON CONFLICT (complex_id) DO UPDATE SET
    instagram_user_id = EXCLUDED.instagram_user_id,
    app_scoped_user_id = EXCLUDED.app_scoped_user_id,
    username          = EXCLUDED.username,
    account_type      = EXCLUDED.account_type,
    access_token      = EXCLUDED.access_token,
    expires_at        = EXCLUDED.expires_at,
    connected_at      = EXCLUDED.connected_at,
    refreshed_at      = EXCLUDED.refreshed_at,
    needs_reconnect   = false;

-- name: GetInstagramConnection :one
-- The status read: everything but the token.
SELECT complex_id, instagram_user_id, username, account_type, expires_at,
       connected_at, refreshed_at, needs_reconnect
FROM instagram_connections
WHERE complex_id = sqlc.arg(complex_id)::uuid;

-- name: DeleteInstagramConnection :one
-- Disconnecting also turns both story switches off, in the same statement so
-- that neither can happen without the other: connecting again publishes
-- nothing until the owner turns a story type back on. Answers how many
-- connections were deleted (0 or 1).
WITH deleted AS (
    DELETE FROM instagram_connections
    WHERE complex_id = sqlc.arg(complex_id)::uuid
    RETURNING complex_id
), stories_off AS (
    UPDATE instagram_story_settings
    SET daily_enabled = false, freed_enabled = false
    WHERE complex_id = sqlc.arg(complex_id)::uuid
      AND (daily_enabled OR freed_enabled)
    RETURNING complex_id
)
SELECT count(*)::int AS deleted FROM deleted;

-- name: DeleteInstagramConnectionsOfUser :many
-- Meta's deauthorize and data-deletion callbacks: every complex connected to
-- the account loses the connection and has its stories turned off, as when the
-- owner disconnects. Meta does not document which of the two ids it sends for
-- this login, so either one matches. connected_before keeps a connection made
-- after the callback was signed.
WITH deleted AS (
    DELETE FROM instagram_connections
    WHERE (instagram_user_id = sqlc.arg(meta_user_id)::text
           OR app_scoped_user_id = sqlc.arg(meta_user_id)::text)
      AND connected_at <= sqlc.arg(connected_before)::timestamptz
    RETURNING complex_id
), stories_off AS (
    UPDATE instagram_story_settings s
    SET daily_enabled = false, freed_enabled = false
    FROM deleted d
    WHERE s.complex_id = d.complex_id
      AND (s.daily_enabled OR s.freed_enabled)
    RETURNING s.complex_id
)
SELECT complex_id FROM deleted;

-- name: ListInstagramConnectionsDueForRefresh :many
-- The live connections whose token expires before refresh_before and was last
-- refreshed before refreshed_before (Meta refuses a token younger than 24 h),
-- and that have not expired yet (an expired token cannot be refreshed). A
-- deleted complex's is never renewed: one stored while the complex was being
-- deleted runs out on its own.
SELECT complex_id, access_token, expires_at
FROM instagram_connections ic
WHERE NOT needs_reconnect
  AND EXISTS (SELECT 1 FROM complexes c WHERE c.id = ic.complex_id AND c.deleted_at IS NULL)
  AND expires_at > sqlc.arg(now)::timestamptz
  AND expires_at < sqlc.arg(refresh_before)::timestamptz
  AND refreshed_at < sqlc.arg(refreshed_before)::timestamptz
ORDER BY expires_at
LIMIT sqlc.arg(row_limit)::int;

-- name: UpdateInstagramToken :execrows
-- Stores a refreshed token. The old expiry is part of the match so a refresh
-- that raced a reconnect does not overwrite the newer token. The app-scoped id
-- fills in connections made before it was kept.
UPDATE instagram_connections
SET access_token = sqlc.arg(access_token)::text,
    expires_at   = sqlc.arg(expires_at)::timestamptz,
    refreshed_at = sqlc.arg(refreshed_at)::timestamptz,
    app_scoped_user_id = COALESCE(sqlc.narg(app_scoped_user_id)::text, app_scoped_user_id)
WHERE complex_id = sqlc.arg(complex_id)::uuid
  AND expires_at = sqlc.arg(old_expires_at)::timestamptz
  AND NOT needs_reconnect;

-- name: MarkExpiredInstagramConnections :execrows
-- A token past its expiry cannot be refreshed: the owner has to reconnect.
UPDATE instagram_connections
SET needs_reconnect = true
WHERE NOT needs_reconnect
  AND expires_at <= sqlc.arg(now)::timestamptz;

-- name: MarkInstagramNeedsReconnect :execrows
-- Meta refused a refresh: the owner revoked access. The old expiry is part of
-- the match so a reconnect that raced it is not marked.
UPDATE instagram_connections
SET needs_reconnect = true
WHERE complex_id = sqlc.arg(complex_id)::uuid
  AND expires_at = sqlc.arg(old_expires_at)::timestamptz
  AND NOT needs_reconnect;

-- name: GetInstagramComplexOwner :one
-- The owner of a live complex, which the OAuth callback checks before it
-- attaches an account.
SELECT owner_id FROM complexes
WHERE id = sqlc.arg(complex_id)::uuid
  AND deleted_at IS NULL;
