-- name: ListActiveComplexesForHubs :many
-- The public city hubs and the sitemap read this. It reads active_complexes, so
-- a soft-deleted venue is absent, and keeps only the switched-on ones. Each row
-- carries one sport per switched-on court of that complex, read from
-- active_courts so a soft-deleted court is absent too.
--
-- The city is not matched here: a hub matches a city case- and accent-insensitively,
-- and this database has no unaccent extension to do that in SQL. Callers group
-- the rows by city themselves. The order is by city then name so the grouping,
-- and the spelling a hub takes from its first row, is stable.
SELECT
    cx.id,
    cx.name,
    cx.slug,
    cx.address,
    cx.city,
    cx.province,
    cx.cover_url,
    cx.logo_url,
    cx.is_active,
    cx.updated_at,
    ARRAY(
        SELECT ac.sport::text
        FROM active_courts ac
        WHERE ac.complex_id = cx.id
          AND ac.is_active
        ORDER BY ac.sport::text
    )::text[] AS court_sports,
    -- The same, for the indoor (techada) courts only: a hub can say how many of a
    -- sport's courts are covered, a fact players search for ("canchas de pádel
    -- techadas en ..."). The court form defaults to outdoor, so indoor is a choice
    -- the owner made, not a default.
    ARRAY(
        SELECT ac.sport::text
        FROM active_courts ac
        WHERE ac.complex_id = cx.id
          AND ac.is_active
          AND ac.court_type = 'indoor'
        ORDER BY ac.sport::text
    )::text[] AS indoor_court_sports
FROM active_complexes cx
WHERE cx.is_active
ORDER BY cx.city, cx.name;

-- name: ListComplexCitiesForHubs :many
-- A city keeps its hub after its last switched-on complex goes, so the hub read
-- needs every city a complex was ever recorded in. This reads the complexes table
-- itself, not active_complexes, so a switched-off or soft-deleted venue still
-- counts. Only the city and the province are selected: nothing else of a deleted
-- complex is public. The city is matched by slug in Go, as in
-- ListActiveComplexesForHubs. Ordered so that a city's spelling and province are
-- stable when several rows share one slug.
SELECT DISTINCT c.city, c.province
FROM complexes c
ORDER BY c.city, c.province;
