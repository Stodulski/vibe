package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/stodulski/vibe-server/internal/data"
)

// maxPaymentItemsWindow caps one session's payment list. A busy day is a few
// dozen payments; the cap only keeps a session left open for weeks from
// answering with an unbounded list.
const maxPaymentItemsWindow = 500

// PaymentItem is one payment taken within a window, with what it paid for,
// so the Caja screen can say who paid and not only how much came in.
type PaymentItem struct {
	ID        uuid.UUID
	CreatedAt time.Time
	Method    string
	// Amount is what the client paid: amount plus service fee, the same total
	// a session's expected cash adds for a cash payment.
	Amount int
	Status string
	// ClientName, CourtName and StartsAt are empty or nil for a payment that is
	// not for a booking (an event registration).
	ClientName string
	CourtName  string
	StartsAt   *time.Time
}

// PaymentItemsWindow lists, newest first, the payments PaymentSummaryByMethodWindow
// totals for the same window: same statuses, same created_at bounds, so the
// list and the totals on one screen always add up to each other. It also lists
// the voided ones (status 'voided', a counter payment the owner reversed): they
// are shown so the till explains itself, flagged by their status, and are in no
// total. A reader summing the list adds every item but the voided ones.
func (m *Store) PaymentItemsWindow(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentItem, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.DB.Query(ctx, `
		SELECT p.id, p.created_at, p.method::text,
		       p.amount + p.service_fee,
		       p.status::text,
		       COALESCE(NULLIF(TRIM(COALESCE(cl.first_name || ' ' || cl.last_name,
		                                     b.client_first_name || ' ' || b.client_last_name)), ''), ''),
		       COALESCE(co.name, ''),
		       lower(b.span)
		FROM payments p
		LEFT JOIN bookings b ON b.id = p.booking_id
		LEFT JOIN courts co ON co.id = b.court_id
		LEFT JOIN clients cl ON cl.id = b.client_id
		WHERE p.complex_id = $1
		  AND (p.status IN `+countedPaymentStatuses+` OR p.status = 'voided')
		  AND p.created_at >= $2
		  AND p.created_at < $3
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT `+fmt.Sprint(maxPaymentItemsWindow),
		complexID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []PaymentItem{}
	for rows.Next() {
		var it PaymentItem
		if err := rows.Scan(&it.ID, &it.CreatedAt, &it.Method, &it.Amount, &it.Status,
			&it.ClientName, &it.CourtName, &it.StartsAt); err != nil {
			return nil, fmt.Errorf("reporting: scan payment item row: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reporting: payment items window: %w", err)
	}
	return items, nil
}
