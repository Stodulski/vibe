package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/stodulski/vibe-server/internal/data"
	"github.com/stodulski/vibe-server/internal/db"
)

// ErrKeyReused reports an Idempotency-Key that already recorded a different
// checkout in this complex. Nothing new is recorded.
var ErrKeyReused = errors.New("sale: idempotency key already recorded a different checkout")

// checkoutFingerprint identifies what a checkout asked for, so the same key
// with another cart is told apart from a retry.
func checkoutFingerprint(items []ItemInput, bookings []BookingPaymentInput, method string, note *string) (string, error) {
	raw, err := json.Marshal(struct {
		Items    []ItemInput
		Bookings []BookingPaymentInput
		Method   string
		Note     *string
	}{append([]ItemInput{}, items...), append([]BookingPaymentInput{}, bookings...), method, note})
	if err != nil {
		return "", fmt.Errorf("sale: fingerprint checkout: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// recordedCheckout returns what key already recorded in this complex, or nil
// when it recorded nothing. The caller must have asked for the open cash session
// FOR UPDATE first: an earlier attempt still running holds that row, so once
// past it this read sees whatever that attempt committed.
//
// The answer is read from the rows as they are now, so a sale voided since comes
// back voided.
func recordedCheckout(ctx context.Context, qtx *db.Queries, complexID uuid.UUID, key, fingerprint string) (*CheckoutResult, error) {
	req, err := qtx.GetCheckoutRequest(ctx, db.GetCheckoutRequestParams{
		ComplexID:      data.UUIDToPg(complexID),
		IdempotencyKey: key,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // "nothing recorded" is an ordinary answer here, not a failure.
	}
	if err != nil {
		return nil, fmt.Errorf("sale: read checkout request: %w", err)
	}
	if req.Fingerprint != fingerprint {
		return nil, ErrKeyReused
	}

	result := &CheckoutResult{Replayed: true}
	entryID := req.CheckoutID
	if req.SaleID.Valid {
		entryID = req.SaleID
		if err := readRecordedSale(ctx, qtx, complexID, data.PgToUUID(req.SaleID), result); err != nil {
			return nil, err
		}
	}

	rows, err := qtx.ListSaleBookingPaymentsByEntryIDs(ctx, db.ListSaleBookingPaymentsByEntryIDsParams{
		EntryIds:  data.UUIDSliceToPg([]uuid.UUID{data.PgToUUID(entryID)}),
		ComplexID: data.UUIDToPg(complexID),
	})
	if err != nil {
		return nil, fmt.Errorf("sale: read recorded booking payments: %w", err)
	}
	for _, r := range rows {
		result.BookingLines = append(result.BookingLines,
			bookingLineFromDB(r.PaymentID, r.BookingID, r.Amount, r.BookingDate, r.StartsAt, r.EndsAt, r.CourtName, r.ClientFirstName, r.ClientLastName))
	}
	return result, nil
}

// readRecordedSale fills result with one recorded sale, its items and the stock
// warnings that hold now.
func readRecordedSale(ctx context.Context, qtx *db.Queries, complexID, saleID uuid.UUID, result *CheckoutResult) error {
	sale, err := qtx.GetSaleByID(ctx, db.GetSaleByIDParams{ID: data.UUIDToPg(saleID), ComplexID: data.UUIDToPg(complexID)})
	if err != nil {
		return fmt.Errorf("sale: read recorded sale: %w", err)
	}
	result.Sale = saleFromDB(sale)

	items, err := qtx.ListSaleItemsBySale(ctx, db.ListSaleItemsBySaleParams{SaleID: data.UUIDToPg(saleID), ComplexID: data.UUIDToPg(complexID)})
	if err != nil {
		return fmt.Errorf("sale: read recorded items: %w", err)
	}
	for _, item := range items {
		result.Items = append(result.Items, saleItemFromDB(item))
	}

	low, err := qtx.ListSaleStockWarnings(ctx, db.ListSaleStockWarningsParams{SaleID: data.UUIDToPg(saleID), ComplexID: data.UUIDToPg(complexID)})
	if err != nil {
		return fmt.Errorf("sale: read recorded stock warnings: %w", err)
	}
	for _, p := range low {
		result.Warnings = append(result.Warnings, StockWarning{
			ProductID:   data.PgToUUID(p.ID),
			ProductName: p.Name,
			StockOnHand: int(p.StockOnHand),
		})
	}
	return nil
}

// recordCheckoutRequest ties key to what this transaction recorded.
func recordCheckoutRequest(ctx context.Context, qtx *db.Queries, complexID uuid.UUID, key, fingerprint string, sale *Sale, checkoutID *uuid.UUID) error {
	var saleID *uuid.UUID
	if sale != nil {
		saleID = &sale.ID
	}
	if err := qtx.InsertCheckoutRequest(ctx, db.InsertCheckoutRequestParams{
		ComplexID:      data.UUIDToPg(complexID),
		IdempotencyKey: key,
		Fingerprint:    fingerprint,
		SaleID:         data.UUIDPtrToPg(saleID),
		CheckoutID:     data.UUIDPtrToPg(checkoutID),
	}); err != nil {
		return fmt.Errorf("sale: record checkout request: %w", err)
	}
	return nil
}
