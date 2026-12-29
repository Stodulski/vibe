-- +goose Up

SET LOCAL lock_timeout = '3s';

-- ============================================================================
-- COMPLEX MP CONNECTION END — when a MercadoPago connection stops working
--
-- A seller can revoke Vibe's access in MercadoPago, and a refresh token can
-- expire. The stored credentials still decrypt, so the complex kept reading as
-- connected while every checkout failed. This column is set when MercadoPago
-- refuses to renew the connection, to the moment it stops working: now when a
-- checkout found the access token refused too, or the access token's expiry
-- when the sweep finds out ahead of time. While it is set the owner is asked to
-- connect again; once it has passed the complex is not connected.
--
-- The tokens and mp_user_id stay: the payment webhook confirms payments of
-- earlier checkouts by comparing their collector with mp_user_id. A connect, a
-- successful refresh and a disconnect clear it. No backfill: NULL is right for
-- every row until MercadoPago refuses it.
--
-- active_complexes freezes its column list when it is created, so it is
-- replaced here with the new column last, in the same order as the table (see
-- 022_complex_instagram.sql).
-- ============================================================================

ALTER TABLE complexes ADD COLUMN mp_connection_ends_at TIMESTAMPTZ;

CREATE OR REPLACE VIEW active_complexes AS
SELECT id, owner_id, name, slug, address, city, province, country_code, currency,
       phone, email, logo_url, cover_url, deposit_percentage, cancellation_hours,
       latitude, longitude, is_active, mp_access_token, mp_refresh_token, mp_user_id,
       deleted_at, created_at, updated_at, amenities, mp_token_expires_at, version,
       description, instagram, mp_connection_ends_at
FROM complexes
WHERE deleted_at IS NULL;

COMMENT ON VIEW active_complexes IS
    'Complexes that are not soft-deleted. Read this, not the table, unless the caller needs deleted rows (admin, audit, slug reservation).';

ALTER VIEW active_complexes SET (security_invoker = true);

-- +goose Down

SET LOCAL lock_timeout = '3s';

-- CREATE OR REPLACE VIEW cannot remove a column, so the view is dropped and
-- rebuilt as 022 left it before the column goes.
DROP VIEW active_complexes;

CREATE VIEW active_complexes AS
SELECT id, owner_id, name, slug, address, city, province, country_code, currency,
       phone, email, logo_url, cover_url, deposit_percentage, cancellation_hours,
       latitude, longitude, is_active, mp_access_token, mp_refresh_token, mp_user_id,
       deleted_at, created_at, updated_at, amenities, mp_token_expires_at, version,
       description, instagram
FROM complexes
WHERE deleted_at IS NULL;

COMMENT ON VIEW active_complexes IS
    'Complexes that are not soft-deleted. Read this, not the table, unless the caller needs deleted rows (admin, audit, slug reservation).';

ALTER VIEW active_complexes SET (security_invoker = true);

ALTER TABLE complexes DROP COLUMN mp_connection_ends_at;
