-- name: ListActiveComplexesForHubs :many
-- The public city hubs and the sitemap read this. It reads active_complexes, so
-- a soft-deleted venue is absent, and keeps only the switched-on ones connected
-- to MercadoPago: a venue that cannot take a booking online is not listed (owner
-- decision 2026-12-04); its own page at /c/<slug> stays up. Each row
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
    -- The coordinates the owner placed the complex at, null when it has none. The
    -- hub index averages them per city to place one pin on the /canchas map.
    cx.latitude,
    cx.longitude,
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
    )::text[] AS indoor_court_sports,
    -- The lowest price of any band of a switched-on court, in centavos per hour,
    -- the figure the complex page shows as "desde $X la hora". A band at zero is
    -- not a price, so it is left out and a complex with none reads 0 (sqlc types
    -- a bare subquery as non-null; no priced band is never a real price of 0).
    COALESCE((
        SELECT MIN(cp.price)
        FROM court_prices cp
        JOIN active_courts ac ON ac.id = cp.court_id
        WHERE ac.complex_id = cx.id
          AND ac.is_active
          AND cp.price > 0
    ), 0)::int AS min_hourly_price,
    -- The amenity keys the owner ticked, as the complex page shows them.
    cx.amenities
FROM active_complexes cx
WHERE cx.is_active
  AND cx.mp_access_token IS NOT NULL
  AND (cx.mp_connection_ends_at IS NULL OR cx.mp_connection_ends_at > now())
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
