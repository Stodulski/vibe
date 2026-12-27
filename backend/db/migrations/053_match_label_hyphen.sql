-- +goose Up
-- A scheduled match's calendar label joins tournament and category with " - "
-- instead of " · ": the owner dropped the middle dot as a separator everywhere
-- (2026-12-01). Same function body as 030 otherwise; CREATE OR REPLACE keeps its
-- owner and grants.
SET LOCAL lock_timeout = '3s';

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION court_event_occupancy(p_complex_id uuid, p_court_ids uuid[], p_from date, p_to date)
RETURNS TABLE (event_id uuid, complex_id uuid, court_id uuid, occurs_on date, span tstzrange, kind text, label text, parent_id uuid)
    LANGUAGE sql
    STABLE
    PARALLEL SAFE
    SET search_path = pg_catalog, public
AS $$
    SELECT o.event_id, o.complex_id, o.court_id, o.occurs_on, o.span, 'event'::text, e.name, NULL::uuid
    FROM open_play_event_occupancy(p_complex_id, p_court_ids, p_from, p_to) o
    JOIN open_play_events e ON e.id = o.event_id
    UNION ALL
    SELECT m.id, m.complex_id, m.court_id, m.scheduled_on,
           tstzrange(
               booking_starts_at(m.scheduled_on, m.start_time),
               booking_starts_at(m.scheduled_on, m.start_time) + make_interval(mins => m.duration_minutes),
               '[)'),
           'match'::text, t.name || ' - ' || c.name, t.id
    FROM tournament_matches m
    JOIN tournament_categories c ON c.id = m.category_id
    JOIN tournaments t ON t.id = c.tournament_id
    JOIN open_play_events ce ON ce.id = c.event_id
    WHERE m.court_id IS NOT NULL
      AND NOT m.bye
      AND t.status = 'active'
      AND ce.status = 'active'
      AND m.scheduled_on BETWEEN p_from AND p_to
      AND (p_complex_id IS NULL OR m.complex_id = p_complex_id)
      AND (p_court_ids IS NULL OR m.court_id = ANY (p_court_ids))
$$;
-- +goose StatementEnd

-- +goose Down
SET LOCAL lock_timeout = '3s';

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION court_event_occupancy(p_complex_id uuid, p_court_ids uuid[], p_from date, p_to date)
RETURNS TABLE (event_id uuid, complex_id uuid, court_id uuid, occurs_on date, span tstzrange, kind text, label text, parent_id uuid)
    LANGUAGE sql
    STABLE
    PARALLEL SAFE
    SET search_path = pg_catalog, public
AS $$
    SELECT o.event_id, o.complex_id, o.court_id, o.occurs_on, o.span, 'event'::text, e.name, NULL::uuid
    FROM open_play_event_occupancy(p_complex_id, p_court_ids, p_from, p_to) o
    JOIN open_play_events e ON e.id = o.event_id
    UNION ALL
    SELECT m.id, m.complex_id, m.court_id, m.scheduled_on,
           tstzrange(
               booking_starts_at(m.scheduled_on, m.start_time),
               booking_starts_at(m.scheduled_on, m.start_time) + make_interval(mins => m.duration_minutes),
               '[)'),
           'match'::text, t.name || ' · ' || c.name, t.id
    FROM tournament_matches m
    JOIN tournament_categories c ON c.id = m.category_id
    JOIN tournaments t ON t.id = c.tournament_id
    JOIN open_play_events ce ON ce.id = c.event_id
    WHERE m.court_id IS NOT NULL
      AND NOT m.bye
      AND t.status = 'active'
      AND ce.status = 'active'
      AND m.scheduled_on BETWEEN p_from AND p_to
      AND (p_complex_id IS NULL OR m.complex_id = p_complex_id)
      AND (p_court_ids IS NULL OR m.court_id = ANY (p_court_ids))
$$;
-- +goose StatementEnd
