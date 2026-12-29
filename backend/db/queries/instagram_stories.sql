-- name: GetInstagramStorySettings :one
-- No row means the defaults (everything off), which the store answers itself.
SELECT daily_enabled, daily_time, freed_enabled, freed_daily_cap
FROM instagram_story_settings
WHERE complex_id = sqlc.arg(complex_id)::uuid;

-- name: UpsertInstagramStorySettings :one
-- daily_starts_on is set only by the save that turns the daily story on (no
-- row yet, or the switch was off): a later save while it stays on keeps it, so
-- moving daily_time does not move the start (038).
INSERT INTO instagram_story_settings (complex_id, daily_enabled, daily_time, freed_enabled, freed_daily_cap, daily_starts_on)
VALUES (
    sqlc.arg(complex_id)::uuid, sqlc.arg(daily_enabled)::boolean, sqlc.arg(daily_time)::text,
    sqlc.arg(freed_enabled)::boolean, sqlc.arg(freed_daily_cap)::int,
    CASE WHEN sqlc.arg(daily_enabled)::boolean THEN sqlc.arg(daily_starts_on)::date END
)
ON CONFLICT (complex_id) DO UPDATE SET
    daily_enabled   = EXCLUDED.daily_enabled,
    daily_time      = EXCLUDED.daily_time,
    freed_enabled   = EXCLUDED.freed_enabled,
    freed_daily_cap = EXCLUDED.freed_daily_cap,
    daily_starts_on = CASE
        WHEN EXCLUDED.daily_enabled AND NOT instagram_story_settings.daily_enabled THEN EXCLUDED.daily_starts_on
        ELSE instagram_story_settings.daily_starts_on
    END
RETURNING daily_enabled, daily_time, freed_enabled, freed_daily_cap;

-- name: LockInstagramStorySettings :one
-- Taken inside the freed-story transaction: two cancellations of the same
-- complex queue one after the other, so the daily cap is never overshot.
SELECT freed_enabled, freed_daily_cap
FROM instagram_story_settings
WHERE complex_id = sqlc.arg(complex_id)::uuid
FOR UPDATE;

-- name: CountInstagramStoriesQueuedOnDay :one
-- Only the stories that went out or still may: one that was skipped or failed
-- does not use up the owner's daily cap.
SELECT count(*)::int AS queued
FROM instagram_stories
WHERE complex_id = sqlc.arg(complex_id)::uuid
  AND kind = sqlc.arg(kind)::text
  AND queued_day = sqlc.arg(queued_day)::date
  AND status IN ('pending', 'published');

-- name: HasCurrentFreedStoryForSlot :one
-- Slots alike (the slot key) get one story: none while one is pending, nor
-- after one published since published_since.
SELECT EXISTS (
    SELECT 1 FROM instagram_stories
    WHERE complex_id = sqlc.arg(complex_id)::uuid
      AND kind = 'freed'
      AND (status = 'pending'
           OR (status = 'published' AND published_at > sqlc.arg(published_since)::timestamptz))
      AND starts_with(dedup_key, sqlc.arg(slot_key)::text)
) AS covered;

-- name: InsertInstagramStory :execrows
-- A story already queued under the same dedup key is left alone: it happens
-- once ever.
INSERT INTO instagram_stories (
    complex_id, kind, dedup_key, image_url, queued_day, slot_starts_at,
    scheduled_for, next_attempt_at
) VALUES (
    sqlc.arg(complex_id)::uuid, sqlc.arg(kind)::text, sqlc.arg(dedup_key)::text,
    sqlc.arg(image_url)::text, sqlc.arg(queued_day)::date, sqlc.narg(slot_starts_at)::timestamptz,
    sqlc.arg(scheduled_for)::timestamptz, sqlc.arg(scheduled_for)::timestamptz
)
ON CONFLICT (complex_id, dedup_key) DO NOTHING;

-- name: ListComplexesDueForDailyStory :many
-- The live complexes whose daily story is on, whose time has come (daily_time
-- is HH:MM, so text order is time order), whose Instagram connection is
-- usable, and that have no daily story for this venue day yet. A daily story
-- turned on after its time today starts on daily_starts_on (038).
SELECT c.id AS complex_id, c.slug
FROM instagram_story_settings s
JOIN complexes c ON c.id = s.complex_id AND c.deleted_at IS NULL
JOIN instagram_connections ic ON ic.complex_id = s.complex_id
WHERE s.daily_enabled
  AND s.daily_time <= sqlc.arg(now_hhmm)::text
  AND (s.daily_starts_on IS NULL OR s.daily_starts_on <= sqlc.arg(today)::date)
  AND NOT ic.needs_reconnect
  AND ic.expires_at > sqlc.arg(now)::timestamptz
  AND NOT EXISTS (
      SELECT 1 FROM instagram_stories st
      WHERE st.complex_id = s.complex_id
        AND st.dedup_key = sqlc.arg(dedup_key)::text
  )
ORDER BY c.id
LIMIT sqlc.arg(row_limit)::int;

-- name: ClaimDueInstagramStories :many
-- Leases the due pending stories to this run. A run that dies leaves the lease
-- to expire, and the next run picks the story up again.
UPDATE instagram_stories
SET locked_until = sqlc.arg(locked_until)::timestamptz
WHERE id IN (
    SELECT id FROM instagram_stories
    WHERE status = 'pending'
      AND next_attempt_at <= sqlc.arg(now)::timestamptz
      AND (locked_until IS NULL OR locked_until < sqlc.arg(now)::timestamptz)
    ORDER BY next_attempt_at, id
    LIMIT sqlc.arg(row_limit)::int
    FOR UPDATE SKIP LOCKED
)
RETURNING id, complex_id, kind, image_url, queued_day, slot_starts_at, scheduled_for,
          attempts, container_id, container_created_at;

-- name: SaveInstagramStoryState :exec
-- Writes back what a run did to a story and releases its lease.
UPDATE instagram_stories
SET status               = sqlc.arg(status)::text,
    attempts             = sqlc.arg(attempts)::int,
    next_attempt_at      = sqlc.arg(next_attempt_at)::timestamptz,
    container_id         = sqlc.narg(container_id)::text,
    container_created_at = sqlc.narg(container_created_at)::timestamptz,
    media_id             = sqlc.narg(media_id)::text,
    published_at         = sqlc.narg(published_at)::timestamptz,
    reason               = sqlc.narg(reason)::text,
    locked_until         = NULL
WHERE id = sqlc.arg(id)::uuid;

-- name: ListRecentInstagramStories :many
SELECT kind, status, scheduled_for, published_at, reason
FROM instagram_stories
WHERE complex_id = sqlc.arg(complex_id)::uuid
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit)::int;

-- name: GetInstagramStoryAccount :one
-- The connection the publisher publishes with, token included (sealed), and
-- the complex's sealed MercadoPago token: without one, or once that
-- connection has ended, there is nothing to book.
SELECT ic.instagram_user_id, ic.access_token, ic.expires_at, ic.needs_reconnect, c.mp_access_token,
       coalesce(c.mp_connection_ends_at <= now(), false)::bool AS mp_connection_ended
FROM instagram_connections ic
JOIN complexes c ON c.id = ic.complex_id
WHERE ic.complex_id = sqlc.arg(complex_id)::uuid;

-- name: MarkInstagramStoryAccountNeedsReconnect :execrows
-- Meta refused the token while publishing (code 190). The failed token's
-- expiry is part of the match, as in MarkInstagramNeedsReconnect, so a
-- reconnect that landed while the story was in flight is not marked.
UPDATE instagram_connections
SET needs_reconnect = true
WHERE complex_id = sqlc.arg(complex_id)::uuid
  AND expires_at = sqlc.arg(old_expires_at)::timestamptz
  AND NOT needs_reconnect;

-- name: SaveInstagramStoryContainer :exec
-- Records a container the moment Meta creates it, before it is checked or
-- published, and keeps the run's lease: whatever happens next, a later run
-- finds this container instead of creating (and publishing) another.
UPDATE instagram_stories
SET container_id         = sqlc.arg(container_id)::text,
    container_created_at = sqlc.arg(container_created_at)::timestamptz
WHERE id = sqlc.arg(id)::uuid;
