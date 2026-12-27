import { describe, expect, it } from 'vitest';
import { HTTPError } from 'ky';
import type { NormalizedOptions } from 'ky';
import { ES_AR } from '@/shared/i18n/es_AR';
import { getFieldErrors, isBookingBalanceConflict, translateServerError } from '@/shared/lib/serverErrors';

/** ky consumes the body before throwing, so the payload lives on `.data`. */
function httpError(status: number, body: unknown): HTTPError {
  const response = new Response(JSON.stringify(body), { status });
  const request = new Request('https://api.vibe.com.ar/api/v1/test', { method: 'POST' });
  const error = new HTTPError(response, request, {} as NormalizedOptions);
  error.data = body;
  return error;
}

describe('translateServerError', () => {
  it('turns category_duplicate into the same-modality-and-level copy', () => {
    expect(translateServerError('category_duplicate')).toBe(
      'Ya hay una categoría con esa modalidad y nivel o suma en este torneo.',
    );
  });

  // Owner request: these API refusals reached the owner in English.
  it('translates the court delete and blocked client refusals', () => {
    expect(translateServerError('cannot delete court while it has active bookings, cancel them first')).toBe(
      ES_AR.courts.deleteHasActiveBookings,
    );
    expect(
      translateServerError('cannot delete court while it has an open-play event (canchas abiertas), cancel it first'),
    ).toBe(ES_AR.courts.deleteHasOpenPlay);
    expect(translateServerError('client is blocked, cannot create booking')).toBe(ES_AR.bookings.clientBlocked);
  });

  it('turns a known code into its Spanish text', () => {
    expect(translateServerError('slug_taken')).toBe(ES_AR.validation.server.slugTaken);
    expect(translateServerError('court_name_taken')).toBe(ES_AR.validation.server.courtNameTaken);
  });

  // The backend still returns prose for messages that have not been converted
  // to codes. Showing an imperfect one beats replacing it with a generic that
  // says less.
  it('passes an unknown value through unchanged', () => {
    expect(translateServerError('some message without a translation yet')).toBe(
      'some message without a translation yet',
    );
  });

  // The products API's own 409 prose (pos-cashbox T5a), matched by exact
  // text rather than a code — see `serverErrors.ts`'s own comment.
  it('turns "cannot stop tracking stock..." into the stock-not-zero copy', () => {
    expect(translateServerError('cannot stop tracking stock while stock_on_hand is not zero')).toBe(
      ES_AR.products.stockNotZero,
    );
  });

  it('turns "this product is not active" into the product-inactive copy', () => {
    expect(translateServerError('this product is not active')).toBe(ES_AR.products.productInactive);
  });

  it('turns "this product does not track stock" into the not-tracking-stock copy', () => {
    expect(translateServerError('this product does not track stock')).toBe(ES_AR.products.productNotTrackingStock);
  });

  // Shared prose: both `products` (restock) and `sales` (POS) answer a
  // closed till with this exact text, so the global mapping stays neutral —
  // never the restock-specific "Para reponer hace falta..." copy, which only
  // `RestockDialog` shows, driven by the till state it reads itself.
  it('turns "no cash session is open" into the neutral cash-closed copy, not the restock-specific one', () => {
    expect(translateServerError('no cash session is open')).toBe(ES_AR.validation.server.cashClosed);
    expect(translateServerError('no cash session is open')).not.toBe(ES_AR.products.restockNeedsOpenTill);
  });

  // `salesCreate`'s per-line 422 (pos-cashbox T5b), also matched by exact
  // English prose rather than a code.
  it('turns "product not found or not active" into the sale-item-not-sellable copy', () => {
    expect(translateServerError('product not found or not active')).toBe(ES_AR.cash.saleItemNotSellable);
  });

  it('turns both of salesVoid\'s "already voided" 409s into the same copy', () => {
    expect(translateServerError('this sale has already been voided')).toBe(ES_AR.cash.saleAlreadyVoided);
    expect(translateServerError("this sale's income movement was already voided and cannot be voided again")).toBe(
      ES_AR.cash.saleAlreadyVoided,
    );
  });
});

describe('getFieldErrors', () => {
  it('reads the field map a failed validation returns', () => {
    const fields = getFieldErrors(
      httpError(422, { title: 'Validation failed', errors: [{ field: 'slug', message: 'slug_taken' }] }),
    );

    expect(fields).toEqual({ slug: ES_AR.validation.server.slugTaken });
  });

  it('translates every field it finds', () => {
    const fields = getFieldErrors(
      httpError(422, {
        title: 'Validation failed',
        errors: [
          { field: 'deposit_amount', message: 'deposit_exceeds_price' },
          { field: 'slug', message: 'slug_taken' },
        ],
      }),
    );

    expect(fields.deposit_amount).toBe(ES_AR.validation.server.depositExceedsPrice);
    expect(fields.slug).toBe(ES_AR.validation.server.slugTaken);
  });

  it.each([
    ['a failure with no fields at all', httpError(500, { title: 'Server error' })],
    ['a non-HTTP failure', new Error('boom')],
    ['no error at all', undefined],
  ])('returns nothing for %s', (_label, error) => {
    expect(getFieldErrors(error)).toEqual({});
  });
});

describe('checkout booking-balance messages', () => {
  it.each([
    [
      "a booking's balance changed since the cart was loaded, reload the balances and try again",
      ES_AR.cash.balanceChangedNotice,
    ],
    ['this booking is already fully paid', ES_AR.cash.balanceChangedNotice],
    [
      'this booking cannot take a payment: it is cancelled, a no-show, or not confirmed yet',
      ES_AR.cash.balanceChangedNotice,
    ],
    [
      'this sale collected booking payments in a cash session that is no longer open, so it cannot be voided',
      ES_AR.cash.saleVoidSessionClosed,
    ],
    [
      'this sale was recorded before sales with booking payments could be voided, so it cannot be voided',
      ES_AR.cash.saleVoidTooOld,
    ],
    [
      'a booking collected in this sale was refunded, cancelled or changed since, so its payment cannot be voided',
      ES_AR.cash.saleVoidBookingChanged,
    ],
    ['add at least one product or booking payment', ES_AR.cash.checkoutNothingToCharge],
    ['booking not found in this complex', ES_AR.cash.bookingNotInComplex],
    ['duplicate booking in the same checkout', ES_AR.cash.bookingDuplicateInCheckout],
  ])('translates %s to Spanish', (english, spanish) => {
    expect(translateServerError(english)).toBe(spanish);
  });

  it('recognises every booking refusal by its 409, and nothing else', () => {
    const stale = httpError(409, {
      title: 'Conflict',
      detail: "a booking's balance changed since the cart was loaded, reload the balances and try again",
    });
    const noSession = httpError(409, { title: 'Conflict', detail: 'no cash session is open' });
    const wrongStatus = httpError(422, { title: 'Validation failed', detail: 'this booking is already fully paid' });

    expect(isBookingBalanceConflict(stale)).toBe(true);
    expect(isBookingBalanceConflict(noSession)).toBe(false);
    expect(isBookingBalanceConflict(wrongStatus)).toBe(false);
    expect(isBookingBalanceConflict(new Error('boom'))).toBe(false);
  });
});
