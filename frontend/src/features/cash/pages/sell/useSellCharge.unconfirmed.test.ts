import { describe, it, expect, vi, beforeEach } from 'vitest';
import { waitFor, act } from '@testing-library/react';
import { toast } from 'sonner';
import { queryKeys } from '@/shared/lib/queryKeys';
import {
  WATER,
  BEER,
  requests,
  due,
  select,
  createApp,
  charge,
  retry,
  settle,
  answer,
  pressCharge,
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

describe('an unconfirmed sale', () => {
  it('blocks a new identical sale until discarded, which then gets a fresh key', async () => {
    const app = createApp();
    const first = await app.open();
    add(first, WATER);
    await charge(first, 1);
    first.unmount();
    await answer(0, 'unanswered');

    const second = await app.open();
    // Its line was set aside with it; this water is the next customer's.
    add(second, WATER);
    await pressCharge(second);
    expect(requests).toHaveLength(1);
    expect(second.result.current.unconfirmed?.itemCount).toBe(1);

    act(() => {
      second.result.current.unconfirmed?.onDiscard();
    });
    expect(second.result.current.unconfirmed).toBeNull();
    act(() => {
      second.result.current.decrementCartLine('p1');
    });
    await charge(second, 2);

    expect(requests[1]?.body).toBe(requests[0]?.body);
    expect(requests[1]?.key).not.toBe(requests[0]?.key);
  });

  it('retries the stored request and key, whatever the method, note and cart are now', async () => {
    const app = createApp();
    const first = await app.open();
    addWaterAndBooking(first);
    act(() => {
      first.result.current.setMethod('transfer');
      first.result.current.setNote('mesa 3');
    });
    await charge(first, 1);
    first.unmount();
    // The server recorded it: the booking no longer owes, so its line is dropped.
    due.bookings = [];
    await answer(0, 'unanswered');
    app.queryClient.removeQueries({ queryKey: queryKeys.cash.bookingsDue('c1') });

    const second = await app.open();
    await waitFor(() => {
      expect(second.result.current.balanceLines).toEqual([]);
    });
    add(second, BEER);
    await retry(second, 2);
    await answer(1, 'ok');

    expect(requests[1]?.key).toBe(requests[0]?.key);
    expect(requests[1]?.body).toBe(requests[0]?.body);
    expect(second.result.current.unconfirmed).toBeNull();
    expect(second.result.current.saleResult?.method).toBe('transfer');
    expect(second.result.current.droppedBalancesNotice).toBe(false);
    expect(loadCart('c1')).toEqual([{ productId: 'p2', quantity: 1 }]);
    expect(toast.success).not.toHaveBeenCalled();
  });
});

describe('resolving a kept sale', () => {
  it('survives a reload in the middle of the charge', async () => {
    const before = await createApp().open();
    add(before, WATER);
    await charge(before, 1);
    before.unmount();
    resetSaleState();

    const after = await createApp().open();
    expect(after.result.current.isCharging).toBe(false);
    await pressCharge(after);
    expect(requests).toHaveLength(1);
    await retry(after, 2);
    await answer(1, 'ok');

    expect(requests[1]?.key).toBe(requests[0]?.key);
    expect(loadCart('c1')).toEqual([]);
  });

  it('sends one request for two taps on retry', async () => {
    const app = createApp();
    await failAfterLeaving(app, 'unanswered');
    const page = await app.open();

    act(() => {
      page.result.current.unconfirmed?.onRetry();
      page.result.current.unconfirmed?.onRetry();
    });
    await settle();

    expect(requests).toHaveLength(2);
    expect(page.result.current.unconfirmed?.isRetrying).toBe(true);
  });
});

describe('which failures keep the sale', () => {
  it('is kept after a 5xx: the server may have recorded the sale', async () => {
    const app = createApp();
    await failAfterLeaving(app, 'server-error');

    const page = await app.open();

    expect(page.result.current.unconfirmed).not.toBeNull();
    expect(loadCart('c1')).toEqual([]);
    expect(toast.error).toHaveBeenCalledTimes(1);
  });

  it('is not kept after a definitive refusal, and the cart stays', async () => {
    const app = createApp();
    await failAfterLeaving(app, 'refused');

    const page = await app.open();

    expect(page.result.current.unconfirmed).toBeNull();
    expect(loadCart('c1')).toEqual([{ productId: 'p1', quantity: 2 }]);
    expect(loadBalanceCart('c1')).toHaveLength(1);
    expect(toast.error).toHaveBeenCalledTimes(1);
  });

  it('is dropped for another user', async () => {
    await failAfterLeaving(createApp(), 'unanswered');

    const other = await createApp('someone-else').open();
    expect(other.result.current.unconfirmed).toBeNull();
    other.unmount();
    const owner = await createApp().open();

    expect(owner.result.current.unconfirmed).toBeNull();
  });

  it('no longer blocks once the backend has forgotten the key (24 h)', async () => {
    const app = createApp();
    await failAfterLeaving(app, 'unanswered');
    const now = vi.spyOn(Date, 'now').mockReturnValue(Date.now() + 24 * 60 * 60 * 1000 + 1);

    const page = await app.open();
    expect(page.result.current.unconfirmed).toBeNull();
    // Its lines are back on the cart, to be charged as a new sale.
    await charge(page, 2);
    now.mockRestore();

    expect(requests[1]?.key).not.toBe(requests[0]?.key);
  });

  it('is not blocked by this one’s unconfirmed sale', async () => {
    const app = createApp();
    await failAfterLeaving(app, 'unanswered');
    select('c2');

    const page = await app.open();
    expect(page.result.current.unconfirmed).toBeNull();
    add(page, BEER);
    await charge(page, 2);
  });
});
