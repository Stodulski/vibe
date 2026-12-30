-- name: InsertOpenPlayEvent :one
INSERT INTO open_play_events (
    complex_id, name, sport, date, start_time, duration_minutes, capacity, price, created_by, tournament_id,
    modality, level_min, level_max
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, sqlc.narg('tournament_id'), $10, $11, $12)
RETURNING *;

-- name: InsertOpenPlayEventCourt :exec
INSERT INTO open_play_event_courts (event_id, complex_id, court_id)
VALUES ($1, $2, $3);

-- name: GetOpenPlayEvent :one
-- The tenant predicate is the explicit half of the isolation the row-level
-- security policies enforce; see GetBookingByID for why it is optional.
SELECT * FROM open_play_events
WHERE id = $1
  AND (sqlc.narg('complex_id')::uuid IS NULL
       OR complex_id = sqlc.narg('complex_id')::uuid);

-- name: LockOpenPlayEvent :one
-- Every write that changes how many spots are taken (a sign-up, a payment
-- confirmed late, the owner cancelling) takes this lock first, so two of them
-- can never both read the same count and both fit into the last spot.
SELECT * FROM open_play_events
WHERE id = $1
FOR UPDATE;

-- name: ListOpenPlayEventCourts :many
SELECT oc.court_id, c.name AS court_name, c.court_type, c.surface, c.has_lighting
FROM open_play_event_courts oc
JOIN courts c ON c.id = oc.court_id
WHERE oc.event_id = $1
ORDER BY c.name, oc.court_id;

-- name: ListOpenPlayEvents :many
-- The events of one complex whose date is in the window, soonest first, with
-- how many spots are taken: confirmed registrations plus the holds still
-- running or kept for their payment check, the count capacity is checked
-- against (CountOpenPlaySpotsTaken).
-- include_cancelled is what the owner's list sets and the public one does not.
-- The sign-up containers of tournament categories are not events a person lists.
SELECT e.*,
       (SELECT count(*) FROM open_play_registrations r
         WHERE r.event_id = e.id AND r.status = 'confirmed')::int AS confirmed_count,
       (SELECT count(*) FROM open_play_registrations r
         WHERE r.event_id = e.id
           AND ((r.status = 'held' AND r.held_until > NOW() - INTERVAL '15 minutes')
             OR (r.status = 'expired' AND r.payment_check_notify AND r.payment_check_due_at IS NOT NULL
                 AND r.held_until > NOW() - INTERVAL '15 minutes')))::int AS held_count
FROM open_play_events e
WHERE e.complex_id = sqlc.arg(complex_id)
  AND e.tournament_id IS NULL
  AND e.date BETWEEN sqlc.arg(date_from)::date AND sqlc.arg(date_to)::date
  AND (sqlc.arg(include_cancelled)::bool OR e.status = 'active')
ORDER BY e.date, e.start_time, e.id
LIMIT sqlc.arg(page_limit)::int;

-- name: CancelOpenPlayEvent :one
-- Only a live event can be cancelled; a second cancel finds nothing.
UPDATE open_play_events
SET status = 'cancelled', cancelled_at = NOW(), cancelled_by = $2, cancel_reason = $3
WHERE id = $1 AND status = 'active'
RETURNING *;

-- name: CountOpenPlaySpotsTaken :one
-- The spots of an event that are not free: registrations paid for, holds
-- still inside their window, and holds whose window ended less than fifteen
-- minutes ago while their payment check is still open (a held row the sweep
-- has not closed yet, or an expired one whose check is due). The first ask is
-- due three minutes after the expiry, and an empty first answer is asked again
-- about five minutes later (MercadoPago's search lags an approval), so the
-- check closes eight to eleven minutes after the window ended. Releasing the
-- spot before that let someone else fill the event while a payment approved in
-- the hold's last seconds was still to be found, and it was then refunded.
-- Fifteen minutes bounds it whatever the check is doing, past its second
-- answer; a check closed after its second empty answer frees the spot then.
-- The grace is written out in every count that reads this rule (open_play.sql,
-- tournaments.sql, place_waitlist.sql, eventstore fillCounts): change them
-- together. An expiry by its own person signing up again
-- (payment_check_notify false) does not count against them. except is the
-- registration being decided about, which never counts against itself (NULL
-- excludes nothing).
SELECT count(*)::int FROM open_play_registrations
WHERE event_id = sqlc.arg(event_id)
  AND (status = 'confirmed'
       OR (status = 'held' AND held_until > NOW() - INTERVAL '15 minutes')
       OR (status = 'expired' AND payment_check_notify AND payment_check_due_at IS NOT NULL
           AND held_until > NOW() - INTERVAL '15 minutes'))
  AND (sqlc.narg('except')::uuid IS NULL OR id <> sqlc.narg('except')::uuid);

-- name: ExpireOpenPlayHoldsOfPhone :exec
-- Lets a person whose own earlier hold ran out sign up again: the one-live-
-- spot-per-phone index would otherwise still count the stale row.
-- The hold is still asked about (payment_check_due_at, three minutes on, as the
-- sweep's expiry), silently: the person is signing up again, so no expiry
-- notice follows. A hold of theirs the sweep already expired, whose check is
-- still open, is made silent too, keeping its due time: the spot it was kept
-- for (CountOpenPlaySpotsTaken) is not held against the person taking a new
-- one.
UPDATE open_play_registrations
SET status = 'expired',
    payment_check_due_at = CASE WHEN status = 'held' THEN NOW() + INTERVAL '3 minutes'
                                ELSE payment_check_due_at END,
    payment_check_notify = false
WHERE event_id = $1 AND phone = $2
  AND ((status = 'held' AND held_until <= NOW())
    OR (status = 'expired' AND payment_check_due_at IS NOT NULL));

-- name: PhoneHoldsAnotherLiveSpot :one
-- Whether the person of a registration (by phone) holds a live spot of the
-- event other than that registration: paid, or a hold still inside its window.
-- A late payment on a hold that ran out is refused when they do: the person
-- signed up again, and confirming the old spot would give them two.
SELECT EXISTS (
  SELECT 1 FROM open_play_registrations
  WHERE event_id = sqlc.arg(event_id) AND phone = sqlc.arg(phone) AND id <> sqlc.arg(except_id)
    AND (status = 'confirmed' OR (status = 'held' AND held_until > NOW()))
) AS taken;

-- name: InsertOpenPlayRegistration :one
-- The hold ends hold_seconds from now on the database's clock, the one every
-- capacity count compares held_until against.
INSERT INTO open_play_registrations (
    event_id, complex_id, first_name, last_name, phone, email,
    price, service_fee, held_until, access_token_hash, hold_ip, player_gender, player_level
)
VALUES (
    sqlc.arg(event_id), sqlc.arg(complex_id), sqlc.arg(first_name), sqlc.arg(last_name),
    sqlc.arg(phone), sqlc.arg(email), sqlc.arg(price), sqlc.arg(service_fee),
    NOW() + make_interval(secs => sqlc.arg(hold_seconds)::float8),
    sqlc.arg(access_token_hash), sqlc.arg(hold_ip),
    sqlc.narg('player_gender')::text, sqlc.narg('player_level')::int
)
RETURNING *;

-- name: GetOpenPlayRegistration :one
SELECT * FROM open_play_registrations
WHERE id = $1
  AND (sqlc.narg('complex_id')::uuid IS NULL
       OR complex_id = sqlc.narg('complex_id')::uuid);

-- name: GetOpenPlayRegistrationByTokenHash :one
SELECT * FROM open_play_registrations
WHERE access_token_hash = $1;

-- name: ListOpenPlayRegistrations :many
-- Every registration of an event with the payment that carries its money (the
-- MercadoPago row first, as GetPaymentByBookingID prefers it), oldest first.
-- Registrations that never held a spot (expired holds) are the caller's to
-- leave out with live_only.
SELECT r.*,
       p.id AS payment_id,
       COALESCE(p.status::text, '')::text AS payment_status,
       COALESCE(p.amount, 0)::int AS payment_amount,
       COALESCE(p.service_fee, 0)::int AS payment_service_fee,
       COALESCE(p.refund_amount, 0)::int AS payment_refund_amount,
       p.mp_payment_id AS payment_mp_payment_id
FROM open_play_registrations r
LEFT JOIN LATERAL (
    SELECT * FROM payments pp
    WHERE pp.registration_id = r.id
    ORDER BY (pp.mp_payment_id IS NOT NULL) DESC, pp.created_at DESC
    LIMIT 1
) p ON TRUE
WHERE r.event_id = sqlc.arg(event_id)
  AND (NOT sqlc.arg(live_only)::bool OR r.status IN ('held', 'confirmed') OR (r.status = 'cancelled' AND p.id IS NOT NULL))
ORDER BY r.created_at, r.id;

-- name: ConfirmOpenPlayRegistration :one
-- A hold that ran out and was swept can still be confirmed by a payment that
-- arrives late, while the event has room (the caller checks, under the event
-- lock).
UPDATE open_play_registrations
SET status = 'confirmed', confirmed_at = NOW()
WHERE id = $1 AND status IN ('held', 'expired')
RETURNING *;

-- name: CancelOpenPlayRegistration :one
-- refund_owed marks, in the cancellation's own write, that the money the
-- registration holds is owed back (migration 040): the refund sweep finishes
-- that refund if the request that cancelled never does.
-- check_payment marks a spot let go while it was still held due a silent payment
-- check: nothing else would ever find a payment of its checkout whose webhook
-- was lost. It is due once the checkout closed with the hold, plus the three
-- minutes an expiry waits. A spot already paid has its money in the ledger, so
-- a check its earlier expiry left open is closed.
UPDATE open_play_registrations
SET status = 'cancelled', cancelled_at = NOW(), cancelled_by = sqlc.arg(cancelled_by),
    refund_intent_at = CASE WHEN sqlc.arg(refund_owed)::bool THEN NOW() END,
    payment_check_due_at = CASE WHEN status = 'held' AND sqlc.arg(check_payment)::bool
                                THEN GREATEST(NOW(), held_until) + INTERVAL '3 minutes' END,
    payment_check_notify = false
WHERE id = sqlc.arg(id) AND status IN ('held', 'confirmed')
RETURNING *;

-- name: LockEventCategoryDraw :one
-- Whether the tournament category an event is the sign-up container of has its
-- draw, read under the category's row lock: the lock the draw itself holds, taken
-- after the event's (payment confirmation takes them in the same order).
SELECT (draw_generated_at IS NOT NULL)::bool AS drawn FROM tournament_categories
WHERE event_id = $1
FOR UPDATE;

-- name: CancelOpenPlayEventRegistrations :many
-- The owner cancelling an event ends every registration of it at once. The rows
-- come back with their previous status, so the caller knows which were paid. The
-- ones still held are marked due a payment check, as CancelOpenPlayRegistration
-- does.
UPDATE open_play_registrations r
SET status = 'cancelled', cancelled_at = NOW(), cancelled_by = 'owner',
    payment_check_due_at = CASE WHEN r.status = 'held'
                                THEN GREATEST(NOW(), r.held_until) + INTERVAL '3 minutes' END,
    payment_check_notify = false
FROM open_play_registrations old
WHERE r.event_id = $1 AND r.status IN ('held', 'confirmed') AND old.id = r.id
RETURNING r.id, old.status AS previous_status;

-- name: ExpireOpenPlayHolds :many
-- The sweep: marks expired the holds nobody paid in time. They stopped counting
-- against capacity the moment held_until passed; this only closes the rows.
-- Every hold opened a MercadoPago checkout, so each is marked due a payment
-- check in the same write: a payment whose webhook never arrived is still
-- found, and the person is told the spot expired only once none was. The first
-- check is due three minutes later, not at once: MercadoPago's search lags
-- behind a payment approved in the hold's last seconds.
UPDATE open_play_registrations
SET status = 'expired', payment_check_due_at = NOW() + INTERVAL '3 minutes', payment_check_notify = true
WHERE status = 'held' AND held_until <= NOW()
RETURNING id, complex_id, event_id;

-- name: ListDueRegistrationPaymentChecks :many
-- The holds that ended unpaid (expired, or cancelled while still held) whose
-- checkout MercadoPago is due to be asked about, oldest first. A confirmed row is
-- no candidate: the late payment that confirmed it already answered the question.
-- Nor is one confirmed and then cancelled, whose money is in the ledger.
SELECT id, complex_id, event_id, payment_checks, payment_check_notify
FROM open_play_registrations
WHERE (status = 'expired' OR (status = 'cancelled' AND confirmed_at IS NULL))
  AND payment_check_due_at <= NOW()
ORDER BY payment_check_due_at
LIMIT sqlc.arg(page_limit)::int;

-- name: CloseRegistrationPaymentCheck :execrows
-- MercadoPago answered, or the sweep gave up: the check is done. Zero rows means
-- another run closed it first.
UPDATE open_play_registrations
SET payment_check_due_at = NULL
WHERE id = $1 AND payment_check_due_at IS NOT NULL;

-- name: DeferRegistrationPaymentCheck :one
-- MercadoPago could not be asked: count the attempt and ask again later, five
-- minutes more for every failed attempt, at most two hours apart.
UPDATE open_play_registrations
SET payment_checks = payment_checks + 1,
    payment_check_due_at = NOW() + make_interval(mins => LEAST(5 * (payment_checks + 1), 120))
WHERE id = $1 AND payment_check_due_at IS NOT NULL
RETURNING payment_checks;

-- name: ListOwnerCancelledRegistrationsStillPaid :many
-- Cancelled registrations whose money is owed back and has not been sent, once
-- the cancellation is older than the grace: the refund the cancel request
-- itself never finished (a crash, a provider outage that outlived its retries).
-- The owner's cancellation always owes it; a participant's only when it came
-- inside the refund window, which its write marked with refund_intent_at. The
-- sweep drives each through the same refund path the cancel uses.
SELECT r.id, r.complex_id
FROM open_play_registrations r
JOIN payments p ON p.registration_id = r.id
WHERE r.status = 'cancelled' AND (r.cancelled_by = 'owner' OR r.refund_intent_at IS NOT NULL)
  AND r.cancelled_at < sqlc.arg(older_than)::timestamptz
  AND p.method = 'mercadopago'
  AND p.status IN ('deposit_paid', 'fully_paid', 'partial_refund')
ORDER BY r.cancelled_at
LIMIT sqlc.arg(page_limit)::int;

-- name: ListOpenPlayRegistrationsForReminder :many
-- The paid spots whose event or tournament category starts within the next day
-- and that were not reminded yet. A plain event starts at its own date and
-- time; a tournament category at its own start (starts_on, starts_at) when the
-- owner gave one, else on the tournament's first day, read as 09:00 so a
-- category without an hour is reminded the morning before rather than at
-- midnight. A spot paid inside that day just got its confirmation and is not
-- reminded again. The partner of a tournament pair comes beside the payer.
SELECT r.id AS registration_id,
       s.starts_at::timestamptz AS starts_at,
       s.has_time::boolean AS has_time,
       p.partner_first_name,
       p.partner_email
FROM open_play_registrations r
JOIN open_play_events e ON e.id = r.event_id
LEFT JOIN tournament_categories c ON c.event_id = e.id
LEFT JOIN tournament_pairs p ON p.registration_id = r.id AND p.status = 'active'
CROSS JOIN LATERAL (
    SELECT CASE
             WHEN e.tournament_id IS NULL THEN booking_starts_at(e.date, e.start_time)
             ELSE booking_starts_at(COALESCE(c.starts_on, e.date), COALESCE(c.starts_at, '09:00'::time))
           END AS starts_at,
           (e.tournament_id IS NULL OR c.starts_at IS NOT NULL) AS has_time
) s
WHERE r.status = 'confirmed'
  AND r.reminder_sent_at IS NULL
  AND e.status = 'active'
  AND s.starts_at > sqlc.arg(now)::timestamptz
  AND s.starts_at <= sqlc.arg(now)::timestamptz + INTERVAL '24 hours'
  AND (r.confirmed_at IS NULL OR r.confirmed_at < s.starts_at - INTERVAL '24 hours')
ORDER BY s.starts_at, r.id;

-- name: MarkOpenPlayRegistrationReminded :exec
UPDATE open_play_registrations
SET reminder_sent_at = NOW()
WHERE id = $1;
