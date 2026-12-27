-- +goose Up

SET LOCAL lock_timeout = '3s';

-- ============================================================================
-- SHARE LINK NUDGE — a lifecycle email for complexes that load their own bookings
-- ============================================================================
-- share_link joins the owner nudge kinds. It goes to a complex that already uses
-- the agenda (three or more bookings that were not cancelled, all loaded from
-- the panel) and has never taken a booking from its public page, so the email
-- hands the owner the link to share. As with 050 there is no launch baseline:
-- the complexes that exist today in that state are exactly the ones this email
-- is for. The 3-day gap after any other nudge lives in the candidate query.

ALTER TABLE owner_nudges DROP CONSTRAINT owner_nudges_kind_known;
ALTER TABLE owner_nudges ADD CONSTRAINT owner_nudges_kind_known
    CHECK (kind IN ('verify_email', 'create_complex', 'add_courts', 'first_bookings', 'connect_mp', 'share_link', 'inactive'));

-- +goose Down

SET LOCAL lock_timeout = '3s';

DELETE FROM owner_nudges WHERE kind = 'share_link';
ALTER TABLE owner_nudges DROP CONSTRAINT owner_nudges_kind_known;
ALTER TABLE owner_nudges ADD CONSTRAINT owner_nudges_kind_known
    CHECK (kind IN ('verify_email', 'create_complex', 'add_courts', 'first_bookings', 'connect_mp', 'inactive'));
