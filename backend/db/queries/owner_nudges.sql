-- name: ClaimOwnerNudge :execrows
-- Records that a nudge is going out. The primary key makes each kind once-only
-- per owner: a second claim inserts nothing.
INSERT INTO owner_nudges (user_id, kind)
VALUES (sqlc.arg(user_id)::uuid, sqlc.arg(kind)::text)
ON CONFLICT (user_id, kind) DO NOTHING;

-- name: ReleaseOwnerNudge :exec
-- Undoes a claim whose email never reached the queue, so the next pass retries it.
DELETE FROM owner_nudges
WHERE user_id = sqlc.arg(user_id)::uuid
  AND kind = sqlc.arg(kind)::text;

-- name: ListVerifyEmailNudgeCandidates :many
SELECT u.id, u.email::text AS email, u.first_name, ''::text AS complex_name
FROM users u
WHERE u.role = 'owner'
  AND u.is_active
  AND NOT u.email_verified
  AND u.created_at <= NOW() - INTERVAL '24 hours'
  AND u.created_at > NOW() - INTERVAL '7 days'
  AND NOT EXISTS (SELECT 1 FROM owner_nudges n WHERE n.user_id = u.id AND n.kind = 'verify_email')
  AND NOT EXISTS (SELECT 1 FROM email_suppressions s WHERE s.email = lower(u.email::text))
ORDER BY u.created_at
LIMIT sqlc.arg(max_rows)::int;

-- name: ListCreateComplexNudgeCandidates :many
SELECT u.id, u.email::text AS email, u.first_name, ''::text AS complex_name
FROM users u
WHERE u.role = 'owner'
  AND u.is_active
  AND u.email_verified
  AND u.created_at <= NOW() - INTERVAL '24 hours'
  AND NOT EXISTS (SELECT 1 FROM complexes c WHERE c.owner_id = u.id AND c.deleted_at IS NULL)
  AND NOT EXISTS (SELECT 1 FROM owner_nudges n WHERE n.user_id = u.id AND n.kind = 'create_complex')
  AND NOT EXISTS (SELECT 1 FROM email_suppressions s WHERE s.email = lower(u.email::text))
ORDER BY u.created_at
LIMIT sqlc.arg(max_rows)::int;

-- name: ListAddCourtsNudgeCandidates :many
-- A complex with nothing a client could book: no live court, or live courts
-- with no price yet. A court without prices cannot be booked either.
SELECT u.id, u.email::text AS email, u.first_name, c.name AS complex_name
FROM complexes c
JOIN users u ON u.id = c.owner_id
WHERE c.deleted_at IS NULL
  AND u.role = 'owner'
  AND u.is_active
  AND c.created_at <= NOW() - INTERVAL '48 hours'
  AND NOT EXISTS (
      SELECT 1 FROM courts k
      JOIN court_prices p ON p.court_id = k.id
      WHERE k.complex_id = c.id AND k.deleted_at IS NULL
  )
  AND NOT EXISTS (SELECT 1 FROM owner_nudges n WHERE n.user_id = u.id AND n.kind = 'add_courts')
  AND NOT EXISTS (SELECT 1 FROM email_suppressions s WHERE s.email = lower(u.email::text))
ORDER BY c.created_at
LIMIT sqlc.arg(max_rows)::int;

-- name: ListFirstBookingsNudgeCandidates :many
-- A complex that can be booked (a live court with a price) and has no booking
-- that was not cancelled, a day after it was created. This is the step most
-- owners stop at, so the email asks them to load the week's bookings.
SELECT u.id, u.email::text AS email, u.first_name, c.name AS complex_name
FROM complexes c
JOIN users u ON u.id = c.owner_id
WHERE c.deleted_at IS NULL
  AND u.role = 'owner'
  AND u.is_active
  AND c.created_at <= NOW() - INTERVAL '24 hours'
  AND EXISTS (
      SELECT 1 FROM courts k
      JOIN court_prices p ON p.court_id = k.id
      WHERE k.complex_id = c.id AND k.deleted_at IS NULL
  )
  AND NOT EXISTS (SELECT 1 FROM bookings b WHERE b.complex_id = c.id AND b.status <> 'cancelled')
  AND NOT EXISTS (SELECT 1 FROM owner_nudges n WHERE n.user_id = u.id AND n.kind = 'first_bookings')
  AND NOT EXISTS (SELECT 1 FROM email_suppressions s WHERE s.email = lower(u.email::text))
ORDER BY c.created_at
LIMIT sqlc.arg(max_rows)::int;

-- name: ListConnectMPNudgeCandidates :many
-- A complex with no MercadoPago account that already uses the panel: at least
-- three bookings that were not cancelled. Asking for MercadoPago before the
-- owner has used the agenda at all asked for the wrong step.
SELECT u.id, u.email::text AS email, u.first_name, c.name AS complex_name
FROM complexes c
JOIN users u ON u.id = c.owner_id
WHERE c.deleted_at IS NULL
  AND u.role = 'owner'
  AND u.is_active
  AND c.mp_access_token IS NULL
  AND (SELECT count(*) FROM bookings b WHERE b.complex_id = c.id AND b.status <> 'cancelled') >= 3
  AND NOT EXISTS (SELECT 1 FROM owner_nudges n WHERE n.user_id = u.id AND n.kind = 'connect_mp')
  AND NOT EXISTS (SELECT 1 FROM email_suppressions s WHERE s.email = lower(u.email::text))
ORDER BY c.created_at
LIMIT sqlc.arg(max_rows)::int;

-- name: ListShareLinkNudgeCandidates :many
-- A live complex that already uses the panel (at least three bookings that were
-- not cancelled) and has never taken a booking from its public page. A public
-- booking is one with created_by NULL (the storefront; the panel always stamps
-- the owner), and one that was cancelled does not count, the same reading of
-- "live booking" as connect_mp. The complex is at least three days old, and no
-- other nudge went to the owner in the last three days, so this email does not
-- land minutes after connect_mp.
SELECT u.id, u.email::text AS email, u.first_name, c.name AS complex_name, c.slug AS slug
FROM complexes c
JOIN users u ON u.id = c.owner_id
WHERE c.deleted_at IS NULL
  AND c.is_active
  AND u.role = 'owner'
  AND u.is_active
  AND c.created_at <= NOW() - INTERVAL '3 days'
  AND (SELECT count(*) FROM bookings b WHERE b.complex_id = c.id AND b.status <> 'cancelled') >= 3
  AND NOT EXISTS (SELECT 1 FROM bookings b WHERE b.complex_id = c.id AND b.created_by IS NULL AND b.status <> 'cancelled')
  AND NOT EXISTS (SELECT 1 FROM owner_nudges n WHERE n.user_id = u.id AND n.kind = 'share_link')
  AND NOT EXISTS (SELECT 1 FROM owner_nudges n WHERE n.user_id = u.id AND n.sent_at > NOW() - INTERVAL '3 days')
  AND NOT EXISTS (SELECT 1 FROM email_suppressions s WHERE s.email = lower(u.email::text))
ORDER BY c.created_at
LIMIT sqlc.arg(max_rows)::int;

-- name: ListInactiveNudgeCandidates :many
-- An owner counts as active from the last request they made, or from account
-- creation when they have never made one. A booking from any source (the
-- public site, the owner's panel, the WhatsApp flow) keeps the complex alive.
SELECT u.id, u.email::text AS email, u.first_name, c.name AS complex_name
FROM complexes c
JOIN users u ON u.id = c.owner_id
WHERE c.deleted_at IS NULL
  AND u.role = 'owner'
  AND u.is_active
  AND COALESCE(u.last_active_at, u.created_at) < NOW() - INTERVAL '3 days'
  AND NOT EXISTS (SELECT 1 FROM bookings b WHERE b.complex_id = c.id AND b.created_at > NOW() - INTERVAL '3 days')
  AND NOT EXISTS (SELECT 1 FROM owner_nudges n WHERE n.user_id = u.id AND n.kind = 'inactive')
  AND NOT EXISTS (SELECT 1 FROM email_suppressions s WHERE s.email = lower(u.email::text))
ORDER BY COALESCE(u.last_active_at, u.created_at)
LIMIT sqlc.arg(max_rows)::int;
