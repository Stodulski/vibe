-- +goose Up

SET LOCAL lock_timeout = '3s';
SET LOCAL app.bypass_tenant = 'on';

-- ============================================================================
-- INSTAGRAM CONNECTION CLEANUP
--
-- app_scoped_user_id is the id Meta knows the account by for Vibe's app (the
-- code exchange's user_id). Meta's deauthorize and data-deletion callbacks name
-- the account, and Meta does not document whether they use this id or
-- instagram_user_id, so both are kept. NULL on connections made before this.
ALTER TABLE instagram_connections ADD COLUMN app_scoped_user_id TEXT;

-- Deleting a complex is a soft delete, so the ON DELETE CASCADE of 036 never
-- ran and the connection, with its sealed token, stayed and kept being
-- refreshed. The delete now removes it; this removes the ones left behind.
DELETE FROM instagram_connections ic
USING complexes c
WHERE c.id = ic.complex_id
  AND c.deleted_at IS NOT NULL;

-- +goose Down

SET LOCAL lock_timeout = '3s';

-- The deleted connections are not restored: their complexes no longer exist.
ALTER TABLE instagram_connections DROP COLUMN app_scoped_user_id;
