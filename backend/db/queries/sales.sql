-- name: InsertSale :one
INSERT INTO sales (complex_id, session_id, method, total, cash_movement_id, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: InsertSaleItem :one
INSERT INTO sale_items (complex_id, sale_id, product_id, product_name, unit_price, quantity, line_total)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetSaleByID :one
SELECT * FROM sales
WHERE id = $1 AND complex_id = $2;

-- name: GetSaleByIDForUpdate :one
-- Void locks the row first, in the same transaction as the write, so two
-- concurrent void attempts on the same sale cannot both read voided_at IS
-- NULL and both proceed — the same reasoning
-- GetCashSessionByIDForUpdate's own comment gives for cash_sessions.
SELECT * FROM sales
WHERE id = $1 AND complex_id = $2
FOR UPDATE;

-- name: VoidSale :one
-- WHERE voided_at IS NULL is a second, cheap guard against the same race
-- GetSaleByIDForUpdate's lock already closes — see that query's comment and
-- sales_forbid_update_after_void (db/migrations/005_pos_sales.sql) for the
-- third, database-level guard. Zero rows means either the sale is gone (it
-- never is, once inserted) or it was already voided; Store.Void tells those
-- apart the same way cashboxstore.Store.Close does for cash_sessions,
-- because the lock above already proved the row exists moments earlier.
UPDATE sales
SET voided_at = $1, voided_by = $2, void_cash_movement_id = $3
WHERE id = $4 AND complex_id = $5 AND voided_at IS NULL
RETURNING *;

-- name: ListSalesByComplex :many
-- Keyset pagination, same shape as cash_sessions' own ListCashSessionsByComplex.
-- has_session_filter is false when the caller asked for every session's
-- sales; the OR's left side short-circuits instead of comparing against a
-- zero-value uuid.
SELECT * FROM sales
WHERE complex_id = $1
  AND (NOT sqlc.arg(has_session_filter)::bool OR session_id = sqlc.arg(session_filter)::uuid)
  AND (NOT sqlc.arg(has_cursor)::bool
       OR (created_at, id) < (sqlc.arg(cursor_created_at)::timestamptz, sqlc.arg(cursor_id)::uuid))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit)::int;

-- name: ListSaleItemsBySale :many
-- One sale's own line items, in the order they were inserted — used by Get
-- and by Void (to know which tracked products to restore stock for is a
-- separate query, ListSaleStockMovements, below; this one is for the
-- response shape).
SELECT * FROM sale_items
WHERE sale_id = $1 AND complex_id = $2
ORDER BY created_at ASC, id ASC;

-- name: ListSaleItemsBySaleIDs :many
-- The batched counterpart to ListSaleItemsBySale, for a page of sales at
-- once (List): one query instead of one per sale on the page.
SELECT * FROM sale_items
WHERE sale_id = ANY(sqlc.arg(sale_ids)::uuid[]) AND complex_id = sqlc.arg(complex_id)::uuid
ORDER BY sale_id, created_at ASC, id ASC;

-- name: ListSaleStockMovements :many
-- Every stock-tracked line item's original debit for one sale — exactly the
-- set Store.Void must reverse with a 'sale_void' row and a stock_on_hand
-- update. Filtered to kind = 'sale' deliberately: a void's own 'sale_void'
-- rows are inserted, in the same call, against this exact sale_id, and must
-- never be read back by this query as something still needing reversal.
SELECT * FROM stock_movements
WHERE sale_id = $1 AND complex_id = $2 AND kind = 'sale'
ORDER BY product_id;

-- name: InsertCheckout :one
-- One checkout that collected booking balances. sale_id is NULL for a checkout
-- with no product lines; the sale is inserted first when there is one.
INSERT INTO checkouts (complex_id, session_id, method, sale_id, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: InsertSaleBookingPayment :one
INSERT INTO sale_booking_payments (complex_id, checkout_id, booking_id, payment_id, amount, collection_before)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListSaleBookingPaymentsByEntryIDs :many
-- The booking lines of a page of sales-list entries, keyed by the entry id: a
-- product sale's id, or a balance-only checkout's id (it has no sale to name).
-- Joined to the booking, court and client so the response can name them
-- without a second round trip per entry.
SELECT COALESCE(ch.sale_id, ch.id)::uuid AS entry_id,
       sbp.payment_id, sbp.booking_id, sbp.amount,
       b.date AS booking_date,
       lower(b.span)::timestamptz AS starts_at,
       upper(b.span)::timestamptz AS ends_at,
       c.name AS court_name,
       COALESCE(cl.first_name, b.client_first_name, '')::text AS client_first_name,
       COALESCE(cl.last_name, b.client_last_name, '')::text AS client_last_name
FROM sale_booking_payments sbp
JOIN checkouts ch ON ch.id = sbp.checkout_id AND ch.complex_id = sbp.complex_id
JOIN bookings b ON b.id = sbp.booking_id AND b.complex_id = sbp.complex_id
JOIN courts c ON c.id = b.court_id
LEFT JOIN clients cl ON cl.id = b.client_id
WHERE sbp.complex_id = sqlc.arg(complex_id)::uuid
  AND (ch.sale_id = ANY(sqlc.arg(entry_ids)::uuid[])
       OR (ch.sale_id IS NULL AND ch.id = ANY(sqlc.arg(entry_ids)::uuid[])))
ORDER BY sbp.created_at ASC, sbp.id ASC;

-- name: ListBookingPaymentLinesByPaymentIDs :many
-- The same booking lines as ListSaleBookingPaymentsByEntryIDs, read from the
-- payments rows directly: a checkout's lines are known by payment id right after
-- it is recorded, before any list query runs.
SELECT p.id AS payment_id, p.booking_id, p.amount,
       b.date AS booking_date,
       lower(b.span)::timestamptz AS starts_at,
       upper(b.span)::timestamptz AS ends_at,
       c.name AS court_name,
       COALESCE(cl.first_name, b.client_first_name, '')::text AS client_first_name,
       COALESCE(cl.last_name, b.client_last_name, '')::text AS client_last_name
FROM payments p
JOIN bookings b ON b.id = p.booking_id AND b.complex_id = p.complex_id
JOIN courts c ON c.id = b.court_id
LEFT JOIN clients cl ON cl.id = b.client_id
WHERE p.id = ANY(sqlc.arg(payment_ids)::uuid[]) AND p.complex_id = sqlc.arg(complex_id)::uuid
ORDER BY p.created_at ASC, p.id ASC;

-- name: ListBalanceOnlyCheckoutsByComplex :many
-- The checkouts of this complex that collected booking balances and no product
-- lines. They have no sales row, so the sales list merges them in (see
-- Store.ListByComplex). Same keyset and session filter as ListSalesByComplex.
-- total is what the checkout collected.
SELECT ch.id, ch.complex_id, ch.session_id, ch.method, ch.created_by, ch.created_at, ch.voided_at, ch.voided_by,
       (SELECT COALESCE(SUM(sbp.amount), 0) FROM sale_booking_payments sbp
        WHERE sbp.checkout_id = ch.id)::int AS total
FROM checkouts ch
WHERE ch.complex_id = $1
  AND ch.sale_id IS NULL
  AND (NOT sqlc.arg(has_session_filter)::bool OR ch.session_id = sqlc.arg(session_filter)::uuid)
  AND (NOT sqlc.arg(has_cursor)::bool
       OR (ch.created_at, ch.id) < (sqlc.arg(cursor_created_at)::timestamptz, sqlc.arg(cursor_id)::uuid))
ORDER BY ch.created_at DESC, ch.id DESC
LIMIT sqlc.arg(page_limit)::int;

-- name: GetBalanceOnlyCheckoutByID :one
-- One balance-only checkout of this complex, read as a list entry. No row means
-- the id is a sale's, or none at all.
SELECT ch.id, ch.complex_id, ch.session_id, ch.method, ch.created_by, ch.created_at, ch.voided_at, ch.voided_by,
       (SELECT COALESCE(SUM(sbp.amount), 0) FROM sale_booking_payments sbp
        WHERE sbp.checkout_id = ch.id)::int AS total
FROM checkouts ch
WHERE ch.id = $1 AND ch.complex_id = $2 AND ch.sale_id IS NULL;

-- name: ListBookingBalancesDue :many
-- The sell page's list: one day's bookings of a complex that still owe money.
-- A balance is price less what the booking has collected (deposit_amount when
-- deposit_paid, the whole price when fully_paid). Only confirmed and completed
-- bookings qualify: cancelled, no-show and pending bookings are never sold
-- against here. A pending booking is confirmed from the booking panel, which
-- re-checks its slot, and that is the only path that may confirm one.
SELECT b.id, b.date AS booking_date,
       lower(b.span)::timestamptz AS starts_at,
       upper(b.span)::timestamptz AS ends_at,
       b.price,
       b.deposit_amount,
       b.collection_status,
       b.status,
       c.name AS court_name,
       COALESCE(cl.first_name, b.client_first_name, '')::text AS client_first_name,
       COALESCE(cl.last_name, b.client_last_name, '')::text AS client_last_name
FROM bookings b
JOIN courts c ON c.id = b.court_id
LEFT JOIN clients cl ON cl.id = b.client_id
WHERE b.complex_id = sqlc.arg(complex_id)::uuid
  -- Occupies the day rather than starting on it: a 23:00-00:30 booking is
  -- cash owed on the night it starts and on the next morning's list alike.
  AND b.span && local_day(sqlc.arg(booking_date)::date)
  AND b.status IN ('confirmed', 'completed')
  AND b.collection_status <> 'fully_paid'
  AND b.price > CASE WHEN b.collection_status = 'deposit_paid' THEN b.deposit_amount ELSE 0 END
ORDER BY lower(b.span) ASC, c.name ASC, b.id ASC;

-- name: GetCheckoutBySaleID :one
-- The checkout a sale was part of, when the sale collected booking balances
-- beside its products. No row means a product-only sale.
SELECT * FROM checkouts
WHERE sale_id = $1 AND complex_id = $2;

-- name: GetCheckoutByIDForUpdate :one
-- Void locks the checkout row so two voids of it cannot both read voided_at IS
-- NULL; the open cash session is already locked by then (see Store.Void).
SELECT * FROM checkouts
WHERE id = $1 AND complex_id = $2
FOR UPDATE;

-- name: ListCheckoutBookingPayments :many
-- The balances one checkout collected: which booking, which payment and how much.
SELECT * FROM sale_booking_payments
WHERE checkout_id = $1 AND complex_id = $2
ORDER BY booking_id;

-- name: VoidCheckout :one
-- WHERE voided_at IS NULL is the second guard behind GetCheckoutByIDForUpdate's
-- lock, the same pairing VoidSale uses.
UPDATE checkouts
SET voided_at = $1, voided_by = $2
WHERE id = $3 AND complex_id = $4 AND voided_at IS NULL
RETURNING *;

-- name: GetCheckoutRequest :one
-- What an Idempotency-Key already recorded in this complex, if anything.
SELECT * FROM checkout_requests
WHERE complex_id = $1 AND idempotency_key = $2;

-- name: InsertCheckoutRequest :exec
-- Written in the checkout's own transaction, so it exists only if the checkout does.
INSERT INTO checkout_requests (complex_id, idempotency_key, fingerprint, sale_id, checkout_id)
VALUES ($1, $2, $3, $4, $5);

-- name: ListSaleStockWarnings :many
-- The tracked products of one sale whose stock is at zero or below now.
SELECT p.id, p.name, p.stock_on_hand
FROM stock_movements sm
JOIN products p ON p.id = sm.product_id AND p.complex_id = sm.complex_id
WHERE sm.sale_id = $1 AND sm.complex_id = $2 AND sm.kind = 'sale' AND p.stock_on_hand <= 0
ORDER BY sm.created_at ASC, sm.id ASC;
