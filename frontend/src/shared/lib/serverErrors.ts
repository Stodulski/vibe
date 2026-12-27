import { ES_AR } from '@/shared/i18n/es_AR';
import { getProblem } from '@/shared/lib/ApiError';

/**
 * The English prose the checkout answers 409 with when a booking balance can
 * no longer be collected as shown (`backend/internal/sales/handlers.go`). All
 * three mean the same thing to the cashier: the day's list moved. The sell
 * page refetches that list and drops the stale balance line.
 */
const BOOKING_BALANCE_CONFLICT_TEXT: Record<string, string> = {
  "a booking's balance changed since the cart was loaded, reload the balances and try again":
    ES_AR.cash.balanceChangedNotice,
  'this booking is already fully paid': ES_AR.cash.balanceChangedNotice,
  'this booking cannot take a payment: it is cancelled, a no-show, or not confirmed yet':
    ES_AR.cash.balanceChangedNotice,
};

/**
 * Text for the error codes the API returns.
 *
 * The backend answers with a code, never a sentence, for anything a person
 * will read — see `internal/httpx/codes.go`. The wording lives here, with the
 * rest of the copy, so it exists in one place instead of two repositories.
 *
 * Keys are API contract: renaming one silently falls back to a generic
 * message, so they change only alongside the backend.
 */
const SERVER_ERROR_TEXT: Record<string, string> = {
  slug_taken: ES_AR.validation.server.slugTaken,
  court_name_taken: ES_AR.validation.server.courtNameTaken,
  deposit_percentage_over_100: ES_AR.validation.server.depositOver100,
  deposit_exceeds_price: ES_AR.validation.server.depositExceedsPrice,
  month_out_of_range: ES_AR.validation.server.monthOutOfRange,
  report_period_in_future: ES_AR.validation.server.reportPeriodInFuture,
  report_period_before_complex_existed: ES_AR.validation.server.reportPeriodBeforeComplex,
  report_export_too_large: ES_AR.dashboard.exportTooLarge,
  report_export_timed_out: ES_AR.dashboard.exportTimedOut,
  // The products API answers these 409s with English prose (`httpx.Conflict`,
  // `backend/internal/products/products.go`) rather than a stable code —
  // matched here by exact text, the same mechanism as the codes above, so the
  // dialog that means something specific by it (`ProductFormDialog`'s "turn
  // off stock tracking") gets the owner-specified Spanish copy instead of raw
  // English.
  'cannot stop tracking stock while stock_on_hand is not zero': ES_AR.products.stockNotZero,
  // Also returned, verbatim, by `sales` (POS) when the till is closed
  // (`backend/internal/sales/sales.go`) — this map is global, so it must stay
  // neutral rather than restock-flavored, or a closed-till sale would toast
  // "Para reponer hace falta...". `RestockDialog` shows its own
  // restock-specific wording independently, from the till state it already
  // reads, not from this mapping.
  'no cash session is open': ES_AR.validation.server.cashClosed,
  'this product is not active': ES_AR.products.productInactive,
  'this product does not track stock': ES_AR.products.productNotTrackingStock,
  // `salesCreate`'s 422 item errors and `salesVoid`'s 409s
  // (`backend/internal/sales/handlers.go`/`sales.go`) — also raw English
  // prose rather than stable codes, same mechanism as the products ones above.
  'product not found or not active': ES_AR.cash.saleItemNotSellable,
  'this sale has already been voided': ES_AR.cash.saleAlreadyVoided,
  "this sale's income movement was already voided and cannot be voided again": ES_AR.cash.saleAlreadyVoided,
  // The checkout's booking-balance refusals (`backend/internal/sales/handlers.go`).
  // All three mean the same thing to the cashier: the day's list moved. The
  // sell page refetches it and drops the stale balance line.
  ...BOOKING_BALANCE_CONFLICT_TEXT,
  'this sale collected booking payments in a cash session that is no longer open, so it cannot be voided':
    ES_AR.cash.saleVoidSessionClosed,
  'this sale was recorded before sales with booking payments could be voided, so it cannot be voided':
    ES_AR.cash.saleVoidTooOld,
  'a booking collected in this sale was refunded, cancelled or changed since, so its payment cannot be voided':
    ES_AR.cash.saleVoidBookingChanged,
  'add at least one product or booking payment': ES_AR.cash.checkoutNothingToCharge,
  'booking not found in this complex': ES_AR.cash.bookingNotInComplex,
  'duplicate booking in the same checkout': ES_AR.cash.bookingDuplicateInCheckout,
  // Court delete and panel booking refusals (`backend/internal/courts/courts.go`,
  // `backend/internal/bookings/service.go` and `series.go`): English prose too.
  // The fixed-bookings delete refusal is not here: `useDeleteCourt` matches its
  // raw text.
  'cannot delete court while it has active bookings, cancel them first': ES_AR.courts.deleteHasActiveBookings,
  'cannot delete court while it has an open-play event (canchas abiertas), cancel it first':
    ES_AR.courts.deleteHasOpenPlay,
  // The wording the API sent before the canchas libres -> canchas abiertas rename,
  // kept while a deploy of the API and the app can be out of step.
  'cannot delete court while it has an open-play event (canchas libres), cancel it first':
    ES_AR.courts.deleteHasOpenPlay,
  'client is blocked, cannot create booking': ES_AR.bookings.clientBlocked,
  // The owner's create-category refusal: one category per modality and level (or suma) per tournament
  // (`backend/internal/httpx/codes.go`, CodeCategoryDuplicate). The sign-up refusals of the public side
  // (suma_too_low, modality_mismatch, level_too_strong, level_out_of_range) are mapped by packages/booking.
  category_duplicate: ES_AR.tournaments.validation.categoryDuplicate,
};

/**
 * Whether a failed checkout was refused because a booking's balance can no
 * longer be collected as the cart shows it (changed, already paid, or the
 * booking is cancelled, a no-show or not payable yet). The problem's `detail`
 * is already translated by `normalizeProblem`, and all three refusals
 * translate to the same notice, so the check is on that translated text
 * together with the 409.
 */
export function isBookingBalanceConflict(error: unknown): boolean {
  const problem = getProblem(error);
  return problem?.status === 409 && problem.detail === ES_AR.cash.balanceChangedNotice;
}

/**
 * Translate one API error value.
 *
 * A known code becomes its Spanish text. Anything else is returned unchanged:
 * the backend still has messages that are prose rather than codes, and showing
 * an imperfect one beats replacing it with a generic that says less.
 */
export function translateServerError(value: string): string {
  return SERVER_ERROR_TEXT[value] ?? value;
}

/**
 * Extract the per-field validation errors out of a failed request.
 *
 * The backend answers a failed validation as problem+json's `errors[]` — one
 * `{field, message}` entry per invalid field, already read into
 * {@link Problem} by `ApiError`. Returns an empty object for any other
 * failure (no error at all, one that never reached the API, a 422 with no
 * field to blame), so callers can treat "no field errors" and "not a
 * validation failure" the same way.
 */
export function getFieldErrors(error: unknown): Record<string, string> {
  const problem = getProblem(error);
  if (!problem) return {};

  const fields: Record<string, string> = {};
  for (const { field, message } of problem.errors) {
    fields[field] = message;
  }
  return fields;
}

/**
 * Text for the `turnstile_token` field's own error codes.
 *
 * Kept out of {@link SERVER_ERROR_TEXT}: `required`/`invalid`/`unavailable`
 * are bare codes the server only ever attaches to this one field (see
 * `TURNSTILE_SECRET_KEY` in the server). Folding them into the global,
 * field-agnostic map would let some unrelated field's future `required`
 * code collide with this wording.
 */
const TURNSTILE_ERROR_TEXT: Record<string, string> = {
  required: ES_AR.auth.turnstileRequired,
  invalid: ES_AR.auth.turnstileInvalid,
  unavailable: ES_AR.auth.turnstileUnavailable,
};

/**
 * Extract and translate the `turnstile_token` field error out of a failed
 * request, if any. Built on {@link getFieldErrors} rather than a separate
 * parser — the raw code passes through `translateServerError` untouched (it
 * isn't in {@link SERVER_ERROR_TEXT}), then gets mapped here.
 */
export function getTurnstileError(error: unknown): string | undefined {
  const code = getFieldErrors(error).turnstile_token;
  return code ? (TURNSTILE_ERROR_TEXT[code] ?? code) : undefined;
}
