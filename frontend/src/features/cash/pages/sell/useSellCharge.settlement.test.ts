import { describe, it, expect, vi, beforeEach } from 'vitest';
import { waitFor, act } from '@testing-library/react';
import { toast } from 'sonner';
import {
  WATER,
  BEER,
  requests,
  select,
  createApp,
  charge,
  settle,
  answer,
  pressCharge,
  add,
  addWaterAndBooking,
  setUpServer,
} from './sellChargeHarness';
import { loadBalanceCart, loadCart, saveCart } from '../../lib/cartStorage';

vi.mock('@/features/complex/hooks/useSelectedComplex', () => ({ useSelectedComplex: vi.fn() }));
vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }));

beforeEach(setUpServer);

describe('a sale that finishes after the owner left Vender', () => {
  it('removes exactly what was charged from the stored cart and announces the sale', async () => {
    const app = createApp();
    const page = await app.open();
    addWaterAndBooking(page);
    await charge(page, 1);
    add(page, BEER);
    page.unmount();

    await answer(0, 'ok');

    expect(loadCart('c1')).toEqual([{ productId: 'p2', quantity: 1 }]);
    expect(loadBalanceCart('c1')).toEqual([]);
    expect(toast.success).toHaveBeenCalledTimes(1);
  });

  it('does not subtract a settled sale again from a cart opened later', async () => {
    const app = createApp();
    const page = await app.open();
    add(page, WATER);
    await charge(page, 1);
    await answer(0, 'ok');
    page.unmount();
    saveCart('c1', [{ productId: 'p1', quantity: 1 }]);

    const second = await app.open();
    await settle();

    expect(second.result.current.lines).toEqual([{ productId: 'p1', quantity: 1 }]);
    expect(loadCart('c1')).toEqual([{ productId: 'p1', quantity: 1 }]);
  });
});

describe('a page that stays or comes back while the sale runs', () => {
  it('keeps the dialog and no toast while mounted, subtracting once', async () => {
    const app = createApp();
    const page = await app.open();
    addWaterAndBooking(page);
    await charge(page, 1);
    add(page, WATER);

    await answer(0, 'ok');

    expect(page.result.current.saleResult).not.toBeNull();
    expect(page.result.current.lines).toEqual([{ productId: 'p1', quantity: 1 }]);
    expect(loadCart('c1')).toEqual([{ productId: 'p1', quantity: 1 }]);
    expect(toast.success).not.toHaveBeenCalled();
  });

  it('cannot charge, keeps new lines and never writes the sold ones back', async () => {
    const app = createApp();
    const first = await app.open();
    addWaterAndBooking(first);
    await charge(first, 1);
    first.unmount();

    const second = await app.open();
    expect(second.result.current.isCharging).toBe(true);
    expect(second.result.current.unconfirmed).toBeNull();
    await pressCharge(second);
    add(second, WATER, BEER);

    await answer(0, 'ok');

    expect(requests).toHaveLength(1);
    const remaining = [
      { productId: 'p1', quantity: 1 },
      { productId: 'p2', quantity: 1 },
    ];
    expect(second.result.current.isCharging).toBe(false);
    expect(second.result.current.lines).toEqual(remaining);
    expect(second.result.current.balanceLines).toEqual([]);
    expect(loadCart('c1')).toEqual(remaining);
    expect(loadBalanceCart('c1')).toEqual([]);
  });
});

describe('the in-flight block', () => {
  it('stays blocked when the query cache is cleared mid-charge (logout, 401)', async () => {
    const app = createApp();
    const first = await app.open();
    add(first, WATER);
    await charge(first, 1);
    first.unmount();
    app.queryClient.clear();
    app.signIn();

    const second = await app.open();
    expect(second.result.current.isCharging).toBe(true);
    await pressCharge(second);

    expect(requests).toHaveLength(1);
  });

  it('sends one request for two taps that land before a rerender', async () => {
    const app = createApp();
    const page = await app.open();
    add(page, WATER);

    act(() => {
      page.result.current.charge();
      page.result.current.charge();
    });
    await answer(0, 'ok');

    expect(requests).toHaveLength(1);
  });
});

describe('another complex', () => {
  it('keeps its cart and charge button while this one is charging', async () => {
    saveCart('c2', [{ productId: 'p1', quantity: 5 }]);
    const app = createApp();
    const page = await app.open();
    addWaterAndBooking(page);
    await charge(page, 1);

    select('c2');
    page.rerender();
    await waitFor(() => {
      expect(page.result.current.lines).toEqual([{ productId: 'p1', quantity: 5 }]);
    });
    expect(page.result.current.isCharging).toBe(false);

    await answer(0, 'ok');

    expect(page.result.current.lines).toEqual([{ productId: 'p1', quantity: 5 }]);
    expect(loadCart('c2')).toEqual([{ productId: 'p1', quantity: 5 }]);
    expect(loadCart('c1')).toEqual([]);
    // No dialog runs for the abandoned complex, so the toast is its only notice.
    expect(toast.success).toHaveBeenCalledTimes(1);
  });

  it('coming back before the response still blocks and then shows the remaining cart', async () => {
    const app = createApp();
    const page = await app.open();
    addWaterAndBooking(page);
    await charge(page, 1);

    select('c2');
    page.rerender();
    await waitFor(() => {
      expect(page.result.current.lines).toEqual([]);
    });
    select('c1');
    page.rerender();
    await waitFor(() => {
      expect(page.result.current.lines).toEqual([{ productId: 'p1', quantity: 2 }]);
    });
    expect(page.result.current.isCharging).toBe(true);

    await answer(0, 'ok');

    expect(page.result.current.lines).toEqual([]);
    expect(loadCart('c1')).toEqual([]);
  });
});
