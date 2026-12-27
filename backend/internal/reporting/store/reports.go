package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/stodulski/vibe-server/internal/data"
)

// argentinaTZ is the zone the reporting period is anchored to. Payments are
// stored in UTC, but an owner's "March" is March in Buenos Aires, so the date
// comparison has to happen in local time.
const argentinaTZ = "America/Argentina/Buenos_Aires"

// PaymentMethodSummary is one row of the monthly report: everything taken
// through a single payment method over the period.
type PaymentMethodSummary struct {
	Method     string `json:"method"`
	Count      int    `json:"count"`
	Amount     int    `json:"amount"`
	ServiceFee int    `json:"service_fee"`
	Refunded   int    `json:"refunded"`
}

// ManualRefundMethodSummary is one method's manual-refund total within a
// window — the cash reconciliation's counterpart to PaymentMethodSummary,
// read off payments.manual_refund_amount/manual_refunded_at
// (db/migrations/006_payment_manual_refunds.sql) rather than created_at, so
// it reports when the money actually left the till, not when the payment was
// originally taken.
type ManualRefundMethodSummary struct {
	Method string `json:"method"`
	Count  int    `json:"count"`
	Amount int    `json:"amount"`
}

// PaymentDetail is one payment as it appears in the exported spreadsheet,
// joined to the booking it paid for.
type PaymentDetail struct {
	CreatedAt time.Time
	// StartsAt and EndsAt are the booked hours as absolute instants, read off
	// bookings.span. They were a pair of clock strings until bookings.end_time was dropped
	// dropped bookings.end_time: an owner exporting a month with a 23:00
	// booking in it read "23:00 - 01:00" in the Horario column, with the row
	// sorted by payment date and nothing saying the play ran into the next day.
	StartsAt      time.Time
	EndsAt        time.Time
	CourtName     string
	ClientName    string
	ClientPhone   string
	BookingPrice  int
	Amount        int
	ServiceFee    int
	RefundAmount  int
	Method        string
	PaymentStatus string
	BookingStatus string
}

// CashSalesSummary is one row of the monthly export's "Caja" section: every
// POS sale taken through a single payment method over the period.
type CashSalesSummary struct {
	Method string
	Count  int
	Total  int
}

// CashCategorySummary is one row of the monthly export's "Caja" section: a
// manual cash movement category (income or expense) totalled over the
// period. It excludes the system 'sale' category — CashSalesByMethod already
// reports that money, by payment method — and every voided movement and void
// row (see CashMovementsByCategory).
type CashCategorySummary struct {
	Kind     string
	Category string
	Count    int
	Total    int
}

// ReportReader provides the aggregate reads behind the monthly report and its
// spreadsheet export.
type ReportReader interface {
	PaymentSummaryByMethod(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentMethodSummary, error)
	PaymentSummaryByMethodWindow(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentMethodSummary, error)
	ManualRefundSummaryByMethodWindow(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]ManualRefundMethodSummary, error)
	PaymentItemsWindow(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentItem, error)
	PaymentSummaryByCourt(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentCourtSummary, error)
	PaymentDetails(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentDetail, error)
	CashSalesByMethod(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]CashSalesSummary, error)
	CashMovementsByCategory(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]CashCategorySummary, error)
}

// ReportStore is the full reporting interface.
type ReportStore interface {
	ReportReader
}

// Store implements ReportStore against PostgreSQL.
//
// These two queries are aggregates spanning payments, bookings, courts and
// clients. They live here rather than in a handler because handlers depend on
// store interfaces, never on the connection pool — the export and the summary
// endpoint previously issued this SQL themselves, and the summary query was
// written out twice.
type Store struct {
	DB *data.DB
}

// countedPaymentStatuses are the payment states that belong in a revenue
// report: money that arrived, and money that was sent back. Pending and failed
// payments are excluded because they never moved.
const countedPaymentStatuses = `('deposit_paid', 'fully_paid', 'refunded', 'refund_pending')`

// PaymentSummaryByMethod totals the period's payments per method.
func (m *Store) PaymentSummaryByMethod(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentMethodSummary, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.DB.Query(ctx, `
		SELECT p.method::text,
		       COUNT(*)::int,
		       COALESCE(SUM(p.amount), 0)::bigint,
		       COALESCE(SUM(p.service_fee), 0)::bigint,
		       COALESCE(SUM(p.refund_amount), 0)::bigint
		FROM payments p
		WHERE p.complex_id = $1
		  AND p.status IN `+countedPaymentStatuses+`
		  AND (p.created_at AT TIME ZONE '`+argentinaTZ+`')::date
		      BETWEEN $2 AND $3
		GROUP BY p.method`,
		complexID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []PaymentMethodSummary
	for rows.Next() {
		var s PaymentMethodSummary
		if err := rows.Scan(&s.Method, &s.Count, &s.Amount, &s.ServiceFee, &s.Refunded); err != nil {
			return nil, fmt.Errorf("reporting: scan payment summary by method row: %w", err)
		}
		summaries = append(summaries, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reporting: payment summary by method: %w", err)
	}
	return summaries, nil
}

// PaymentSummaryByMethodWindow is PaymentSummaryByMethod over a precise
// timestamp window rather than a calendar period — what a cash session's
// reconciliation needs (its own opened_at to closed_at-or-now, which almost
// never lines up with local midnight). Same countedPaymentStatuses filter,
// so a session's "cash booking payments collected" and the monthly report's
// "money that came in" can never disagree about what counts.
func (m *Store) PaymentSummaryByMethodWindow(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentMethodSummary, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.DB.Query(ctx, `
		SELECT p.method::text,
		       COUNT(*)::int,
		       COALESCE(SUM(p.amount), 0)::bigint,
		       COALESCE(SUM(p.service_fee), 0)::bigint,
		       COALESCE(SUM(p.refund_amount), 0)::bigint
		FROM payments p
		WHERE p.complex_id = $1
		  AND p.status IN `+countedPaymentStatuses+`
		  AND p.created_at >= $2
		  AND p.created_at < $3
		GROUP BY p.method`,
		complexID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []PaymentMethodSummary
	for rows.Next() {
		var s PaymentMethodSummary
		if err := rows.Scan(&s.Method, &s.Count, &s.Amount, &s.ServiceFee, &s.Refunded); err != nil {
			return nil, fmt.Errorf("reporting: scan payment summary by method window row: %w", err)
		}
		summaries = append(summaries, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reporting: payment summary by method window: %w", err)
	}
	return summaries, nil
}

// ManualRefundSummaryByMethodWindow totals, per method, the manual refunds
// confirmed within [from, to) — a cash session's own window
// (opened_at to closed_at-or-now). Filtered on manual_refunded_at, the
// transaction time applyManualRefundRows writes
// (internal/payments/store/refunds.go), not created_at: a refund confirmed
// today against a payment taken last month belongs in TODAY's window, the
// same way the cash actually left the till today. Only 'cash' feeds a
// session's expected cash (sumCashManualRefunds, internal/cashbox/service.go);
// every other method's row is informational, the same split
// PaymentSummaryByMethodWindow's own rows get.
func (m *Store) ManualRefundSummaryByMethodWindow(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]ManualRefundMethodSummary, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.DB.Query(ctx, `
		SELECT p.method::text,
		       COUNT(*)::int,
		       COALESCE(SUM(p.manual_refund_amount), 0)::bigint
		FROM payments p
		WHERE p.complex_id = $1
		  AND p.manual_refunded_at >= $2
		  AND p.manual_refunded_at < $3
		GROUP BY p.method`,
		complexID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []ManualRefundMethodSummary
	for rows.Next() {
		var s ManualRefundMethodSummary
		if err := rows.Scan(&s.Method, &s.Count, &s.Amount); err != nil {
			return nil, fmt.Errorf("reporting: scan manual refund summary by method window row: %w", err)
		}
		summaries = append(summaries, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reporting: manual refund summary by method window: %w", err)
	}
	return summaries, nil
}

// CashSalesByMethod totals the period's POS sales per payment method, for the
// monthly export's "Caja" section.
//
// voided_at IS NULL excludes voided sales entirely — a void never counts as
// income, whichever method it was made in. Ranged the same way
// PaymentSummaryByMethod is (a calendar date in the venue's time zone), so
// the two blocks of the export describe the same month.
func (m *Store) CashSalesByMethod(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]CashSalesSummary, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.DB.Query(ctx, `
		SELECT s.method::text,
		       COUNT(*)::int,
		       COALESCE(SUM(s.total), 0)::bigint
		FROM sales s
		WHERE s.complex_id = $1
		  AND s.voided_at IS NULL
		  AND (s.created_at AT TIME ZONE '`+argentinaTZ+`')::date
		      BETWEEN $2 AND $3
		GROUP BY s.method`,
		complexID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []CashSalesSummary
	for rows.Next() {
		var s CashSalesSummary
		if err := rows.Scan(&s.Method, &s.Count, &s.Total); err != nil {
			return nil, fmt.Errorf("reporting: scan cash sales by method row: %w", err)
		}
		summaries = append(summaries, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reporting: cash sales by method: %w", err)
	}
	return summaries, nil
}

// CashMovementsByCategory totals the period's manual cash movements per
// (kind, category), for the monthly export's "Caja" section: manual income
// (excluding the system 'sale' category, which CashSalesByMethod already
// reports by payment method) and expenses (including the system 'restock'
// category).
//
// Two things are excluded together, deliberately, and both by the same
// self-join rather than a stored "is this voided" flag: a void row itself
// (m.voids_movement_id IS NULL keeps only ordinary rows) and any row that has
// been voided (the NOT EXISTS subquery). A voided movement and its void
// carry opposite kinds and would otherwise cancel out in the SUM anyway, but
// leaving them in would still double the Count and — for a movement voided
// in one period and made in another — misplace the money in whichever
// period the void landed in.
func (m *Store) CashMovementsByCategory(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]CashCategorySummary, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.DB.Query(ctx, `
		SELECT cm.kind,
		       cm.category,
		       COUNT(*)::int,
		       COALESCE(SUM(cm.amount), 0)::bigint
		FROM cash_movements cm
		WHERE cm.complex_id = $1
		  AND cm.category <> 'sale'
		  AND cm.voids_movement_id IS NULL
		  AND NOT EXISTS (
		      SELECT 1 FROM cash_movements v WHERE v.voids_movement_id = cm.id
		  )
		  AND (cm.created_at AT TIME ZONE '`+argentinaTZ+`')::date
		      BETWEEN $2 AND $3
		GROUP BY cm.kind, cm.category`,
		complexID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []CashCategorySummary
	for rows.Next() {
		var s CashCategorySummary
		if err := rows.Scan(&s.Kind, &s.Category, &s.Count, &s.Total); err != nil {
			return nil, fmt.Errorf("reporting: scan cash movements by category row: %w", err)
		}
		summaries = append(summaries, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reporting: cash movements by category: %w", err)
	}
	return summaries, nil
}

// PaymentCourtSummary is one row of the per-court breakdown: everything taken
// on a single court over the period.
//
// CourtName is what the court was called when the report ran, and it is empty
// for a payment whose court has since been hard-deleted — the join is LEFT so
// the money still shows up rather than vanishing with the court.
type PaymentCourtSummary struct {
	CourtID    string `json:"court_id"`
	CourtName  string `json:"court_name"`
	Count      int    `json:"count"`
	Amount     int    `json:"amount"`
	ServiceFee int    `json:"service_fee"`
	Refunded   int    `json:"refunded"`
}

// PaymentSummaryByCourt totals the period's payments per court.
//
// The same query as PaymentSummaryByMethod with the grouping moved, and
// deliberately so: both answer "what came in", so they must share the status
// filter and the date predicate or the two breakdowns of one month would not
// add up to the same number.
//
// Ranged over payments.created_at, not over the booking's span. This is a
// money question — a court played in July and paid for in August earned that
// money in August, and reading it any other way would put the per-court rows
// at odds with every other figure on the report.
func (m *Store) PaymentSummaryByCourt(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentCourtSummary, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.DB.Query(ctx, `
		SELECT COALESCE(b.court_id::text, ''),
		       COALESCE(co.name, ''),
		       COUNT(*)::int,
		       COALESCE(SUM(p.amount), 0)::bigint,
		       COALESCE(SUM(p.service_fee), 0)::bigint,
		       COALESCE(SUM(p.refund_amount), 0)::bigint
		FROM payments p
		JOIN bookings b ON b.id = p.booking_id
		LEFT JOIN courts co ON co.id = b.court_id
		WHERE p.complex_id = $1
		  AND p.status IN `+countedPaymentStatuses+`
		  AND (p.created_at AT TIME ZONE '`+argentinaTZ+`')::date
		      BETWEEN $2 AND $3
		GROUP BY b.court_id, co.name
		ORDER BY SUM(p.amount) DESC`,
		complexID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []PaymentCourtSummary
	for rows.Next() {
		var s PaymentCourtSummary
		if err := rows.Scan(&s.CourtID, &s.CourtName, &s.Count, &s.Amount, &s.ServiceFee, &s.Refunded); err != nil {
			return nil, fmt.Errorf("reporting: scan payment summary by court row: %w", err)
		}
		summaries = append(summaries, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reporting: payment summary by court: %w", err)
	}
	return summaries, nil
}

// PaymentDetails returns every payment in the period with its booking, court
// and client, ordered oldest first so the spreadsheet reads chronologically.
//
// Unlike the summary it counts every status, because the export is a ledger:
// an owner reconciling their month needs to see the failed attempts too.
func (m *Store) PaymentDetails(ctx context.Context, complexID uuid.UUID, from, to time.Time) ([]PaymentDetail, error) {
	ctx, cancel := data.QueryContext(ctx)
	defer cancel()

	rows, err := m.DB.Query(ctx, `
		SELECT p.created_at, lower(b.span), upper(b.span),
		       COALESCE(co.name, ''),
		       COALESCE(cl.first_name || ' ' || cl.last_name, b.client_first_name || ' ' || b.client_last_name, ''),
		       COALESCE(cl.phone, b.client_phone, ''),
		       b.price, p.amount, p.service_fee, p.refund_amount,
		       p.method::text, p.status::text, b.status::text
		FROM payments p
		JOIN bookings b ON b.id = p.booking_id
		LEFT JOIN courts co ON co.id = b.court_id
		LEFT JOIN clients cl ON cl.id = b.client_id
		WHERE p.complex_id = $1
		  AND (p.created_at AT TIME ZONE '`+argentinaTZ+`')::date
		      BETWEEN $2 AND $3
		ORDER BY p.created_at ASC`,
		complexID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var details []PaymentDetail
	for rows.Next() {
		var d PaymentDetail
		err := rows.Scan(
			&d.CreatedAt, &d.StartsAt, &d.EndsAt,
			&d.CourtName, &d.ClientName, &d.ClientPhone,
			&d.BookingPrice, &d.Amount, &d.ServiceFee, &d.RefundAmount,
			&d.Method, &d.PaymentStatus, &d.BookingStatus,
		)
		if err != nil {
			return nil, fmt.Errorf("reporting: scan payment detail row: %w", err)
		}
		details = append(details, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reporting: payment details: %w", err)
	}
	return details, nil
}
