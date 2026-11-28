-- +goose Up

SET LOCAL lock_timeout = '3s';

-- ============================================================================
-- FIRST BOOKINGS NUDGE — a lifecycle email for complexes that never took a booking
-- ============================================================================
-- first_bookings joins the owner nudge kinds. Production data (2026-11-28) showed
-- 12 of 17 complexes finishing setup (courts, prices, hours) in one session and
-- never loading a booking, while the email they got next asked them to connect
-- MercadoPago. As with 023 there is no launch baseline: the complexes that exist
-- today with courts and no booking are exactly the ones this email is for.

ALTER TABLE owner_nudges DROP CONSTRAINT owner_nudges_kind_known;
ALTER TABLE owner_nudges ADD CONSTRAINT owner_nudges_kind_known
    CHECK (kind IN ('verify_email', 'create_complex', 'add_courts', 'first_bookings', 'connect_mp', 'inactive'));

-- +goose Down

SET LOCAL lock_timeout = '3s';

DELETE FROM owner_nudges WHERE kind = 'first_bookings';
ALTER TABLE owner_nudges DROP CONSTRAINT owner_nudges_kind_known;
ALTER TABLE owner_nudges ADD CONSTRAINT owner_nudges_kind_known
    CHECK (kind IN ('verify_email', 'create_complex', 'add_courts', 'connect_mp', 'inactive'));
