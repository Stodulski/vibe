import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { waitFor, act } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { server } from '@/test/msw/server';
import { queryKeys } from '@/shared/lib/queryKeys';
import {
  WATER,
  BEER,
  requests,
  due,
  createApp,
  charge,
  retry,
  settle,
  answer,
  add,
  addWaterAndBooking,
  failAfterLeaving,
  setUpServer,
} from './sellChargeHarness';
import { loadBalanceCart, loadCart } from '../../lib/cartStorage';
import { resetSaleState } from '../../lib/saleState';

vi.mock('@/features/complex/hooks/useSelectedComplex', () => ({ useSelectedComplex: vi.fn() }));
vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }));

beforeEach(setUpServer);
afterEach(() => {
  vi.restoreAllMocks();
});

const water = (quantity: number) => ({ productId: 'p1', quantity });
const beer = (quantity: number) => ({ productId: 'p2', quantity });

/** An app whose first charge (two waters and the booking) got no answer, and its page opened again. */
async function withUnconfirmed() {
  const app = createApp();
  await failAfterLeaving(app, 'unanswered');
  const page = await app.open();
  return { app, page };
}

describe('the lines of an unconfirmed sale', () => {
  it('leave the cart for the attempt, once', async () => {
    const { app, page } = await withUnconfirmed();

    expect(page.result.current.lines).toEqual([]);
    expect(page.result.current.balanceLines).toEqual([]);
    expect(loadCart('c1')).toEqual([]);
    add(page, WATER, WATER, WATER);
    page.unmount();
    const again = await app.open();

    expect(again.result.current.lines).toEqual([water(3)]);
  });

  it('are set aside after a reload mid-charge, without a dropped-balance notice', async () => {
    const before = await createApp().open();
    addWaterAndBooking(before);
    await charge(before, 1);
    before.unmount();
    resetSaleState();
    // The server had recorded it, so the day's list no longer owes the booking.
    due.bookings = [];

    const after = await createApp().open();
    await settle();

    expect(after.result.current.lines).toEqual([]);
    expect(after.result.current.balanceLines).toEqual([]);
    expect(after.result.current.droppedBalancesNotice).toBe(false);
  });

  it('raise no dropped-balance notice when the list is refetched mid-charge', async () => {
    const app = createApp();
    const page = await app.open();
    addWaterAndBooking(page);
    await charge(page, 1);
    due.bookings = [];
    await act(async () => {
      await app.queryClient.invalidateQueries({ queryKey: queryKeys.cash.bookingsDue('c1') });
    });
    await waitFor(() => {
      expect(page.result.current.balanceLines).toEqual([]);
    });

    await answer(0, 'unanswered');

    expect(page.result.current.droppedBalancesNotice).toBe(false);
  });

  it('are not subtracted again from the next customer’s cart by a successful retry', async () => {
    const { page } = await withUnconfirmed();
    // The owner clears whatever is on the cart and serves someone else.
    act(() => {
      page.result.current.removeCartLine('p1');
    });
    add(page, WATER);

    await retry(page, 2);
    await answer(1, 'ok');

    expect(page.result.current.lines).toEqual([water(1)]);
    expect(loadCart('c1')).toEqual([water(1)]);
  });
});

describe('putting set-aside lines back', () => {
  it('come back on discard, merged with what is on the cart', async () => {
    const { page } = await withUnconfirmed();
    add(page, WATER, BEER);

    act(() => {
      page.result.current.unconfirmed?.onDiscard();
    });

    expect(page.result.current.lines).toEqual([water(3), beer(1)]);
    expect(loadCart('c1')).toEqual([water(3), beer(1)]);
    expect(page.result.current.balanceLines).toHaveLength(1);
    expect(loadBalanceCart('c1')).toHaveLength(1);
  });

  it('do not bring back a booking the day’s list no longer owes', async () => {
    const { app, page } = await withUnconfirmed();
    due.bookings = [];

    act(() => {
      page.result.current.unconfirmed?.onDiscard();
    });
    await act(async () => {
      await app.queryClient.refetchQueries({ queryKey: queryKeys.cash.bookingsDue('c1') });
    });

    await waitFor(() => {
      expect(page.result.current.balanceLines).toEqual([]);
    });
    expect(page.result.current.lines).toEqual([water(2)]);
  });

  it('come back with their line errors when a retry is definitively refused', async () => {
    const { page } = await withUnconfirmed();

    await retry(page, 2);
    await answer(1, {
      status: 422,
      body: {
        title: 'Validation failed',
        errors: [{ field: 'items[0].product_id', message: 'product not found or not active' }],
      },
    });

    expect(page.result.current.unconfirmed).toBeNull();
    expect(page.result.current.lines).toEqual([water(2)]);
    expect(page.result.current.balanceLines).toHaveLength(1);
    expect(page.result.current.lineErrors.p1).toBeDefined();
  });
});

describe('a refused retry', () => {
  const keyReuse = {
    type: 'https://vibe.com.ar/problems/conflict',
    detail: 'this Idempotency-Key was already used for a different request',
  };

  it.each([
    ['401', { status: 401 }],
    ['403 (CSRF)', { status: 403 }],
    ['404 (complex guard)', { status: 404 }],
    ['409 key reuse', { status: 409, body: keyReuse }],
    ['429', { status: 429 }],
  ])('keeps the attempt on a %s, which proves nothing about the first request', async (_name, outcome) => {
    server.use(http.post('*/auth/refresh', () => HttpResponse.json({ csrf_token: 'csrf' })));
    const { page } = await withUnconfirmed();

    await retry(page, 2);
    // A 401 is refreshed and sent once more; both get the same refusal.
    requests[1]?.answer(outcome);
    await settle();
    requests[2]?.answer(outcome);
    await settle();

    expect(page.result.current.unconfirmed).not.toBeNull();
    expect(page.result.current.lines).toEqual([]);
  });

  it.each([400, 409, 422])('drops the attempt on a %i, answered after the key check', async (status) => {
    const { page } = await withUnconfirmed();

    await retry(page, 2);
    await answer(1, { status });

    expect(page.result.current.unconfirmed).toBeNull();
    expect(page.result.current.lines).toEqual([water(2)]);
  });
});

describe('the session', () => {
  it('hides the attempt while signed out and shows it again to the same user', async () => {
    const app = createApp();
    await failAfterLeaving(app, 'unanswered');

    app.queryClient.setQueryData(queryKeys.auth.me, { user: null, pendingEmail: null });
    const page = await app.open();
    expect(page.result.current.unconfirmed).toBeNull();
    act(() => {
      app.signIn();
    });

    await waitFor(() => {
      expect(page.result.current.unconfirmed?.itemCount).toBe(3);
    });
  });

  it('keeps the attempt when the charge ends in a real 401 with no refresh left', async () => {
    server.use(http.post('*/auth/refresh', () => HttpResponse.json({ title: 'no' }, { status: 401 })));
    const app = createApp();
    const page = await app.open();
    add(page, WATER);
    await charge(page, 1);
    page.unmount();

    await answer(0, { status: 401 });
    // The refresh is tried twice, the second time after a short delay.
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 900));
    });
    const after = await app.open();

    expect(after.result.current.unconfirmed?.itemCount).toBe(1);
    expect(after.result.current.lines).toEqual([]);
  });
});

describe('with storage refusing writes', () => {
  it('keeps the lines added meanwhile, on this page and the next', async () => {
    vi.spyOn(window.sessionStorage, 'setItem').mockImplementation(() => {
      throw new Error('QuotaExceededError');
    });
    const app = createApp();
    const page = await app.open();
    add(page, WATER);
    await charge(page, 1);
    add(page, BEER);

    await answer(0, 'ok');

    expect(page.result.current.lines).toEqual([beer(1)]);
    page.unmount();
    const again = await app.open();
    expect(again.result.current.lines).toEqual([beer(1)]);
  });
});
