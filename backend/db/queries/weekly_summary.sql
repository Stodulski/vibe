-- name: ListWeeklySummaryCandidates :many
-- The owners due the Monday summary: a live complex with at least one booking
-- dated in the week [week_start, week_end] that took the court's hours and was
-- not an abandoned storefront checkout. The booking test is the dashboard's:
-- status outside ('cancelled', 'no_show') (slotguard.ReleasedBookingStatuses)
-- and not slotguard.UnpaidPublicBooking.
--
-- collected is what the venue took in the week, by the Argentine calendar day of
-- the record: booking payments in a collected status (paymentstatus.CollectedStatuses,
-- the dashboard's revenue rule: MercadoPago, cash and transfer, including a
-- booking balance paid at a counter sale) plus the products of sales that were not
-- voided. A sale's total holds its products only, so nothing is counted twice.
SELECT u.id, u.email::text AS email, u.first_name,
       c.id AS complex_id, c.name AS complex_name, c.slug AS slug,
       bk.played AS bookings,
       (pay.total + sold.total)::bigint AS collected
FROM complexes c
JOIN users u ON u.id = c.owner_id
CROSS JOIN LATERAL (
    SELECT count(*)::int AS played
    FROM bookings b
    WHERE b.complex_id = c.id
      AND b.date BETWEEN sqlc.arg(week_start)::date AND sqlc.arg(week_end)::date
      AND b.status NOT IN ('cancelled', 'no_show')
      AND NOT (b.created_by IS NULL AND b.collection_status = 'unpaid' AND b.status IN ('pending', 'cancelled'))
) bk
CROSS JOIN LATERAL (
    SELECT COALESCE(SUM(p.amount), 0)::bigint AS total
    FROM payments p
    WHERE p.complex_id = c.id
      AND p.status IN ('deposit_paid', 'fully_paid', 'refund_pending', 'partial_refund')
      AND (p.created_at AT TIME ZONE 'America/Argentina/Buenos_Aires')::date BETWEEN sqlc.arg(week_start)::date AND sqlc.arg(week_end)::date
) pay
CROSS JOIN LATERAL (
    SELECT COALESCE(SUM(s.total), 0)::bigint AS total
    FROM sales s
    WHERE s.complex_id = c.id
      AND s.voided_at IS NULL
      AND (s.created_at AT TIME ZONE 'America/Argentina/Buenos_Aires')::date BETWEEN sqlc.arg(week_start)::date AND sqlc.arg(week_end)::date
) sold
WHERE c.deleted_at IS NULL
  AND c.is_active
  AND u.role = 'owner'
  AND u.is_active
  AND bk.played > 0
  AND NOT EXISTS (SELECT 1 FROM email_suppressions s WHERE s.email = lower(u.email::text))
ORDER BY u.created_at, u.id
LIMIT sqlc.arg(max_rows)::int;
