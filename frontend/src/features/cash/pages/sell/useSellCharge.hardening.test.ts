import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { act, waitFor } from '@testing-library/react';
import { onlineManager } from '@tanstack/react-query';
import { http, HttpResponse } from 'msw';
import { server } from '@/test/msw/server';
import { queryKeys } from '@/shared/lib/queryKeys';
import { makeBalanceDue } from '@/test/factories';
import { COUNTER_PAYMENT_METHODS } from '@/shared/lib/paymentMethods';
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
  failAfterLeaving,
  setUpServer,
  type Page,
} from './sellChargeHarness';
import { loadCart, saveCart } from '../../lib/cartStorage';
import { putBack } from '../../lib/saleState';

vi.mock('@/features/complex/hooks/useSelectedComplex', () => ({ useSelectedComplex: vi.fn() }));
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

const DAY = 24 * 60 * 60 * 1000;

beforeEach(setUpServer);
afterEach(() => {
  onlineManager.setOnline(true);
  vi.restoreAllMocks();
});

/** A charge of two waters and the booking that was never answered, seen from a fresh page. */
async function withKeptSale() {
  const app = createApp();
  await failAfterLeaving(app, 'unanswered');
  const page = await app.open();
  return { app, page };
}

const lines = (page: Page) => page.result.current.lines;
const balanceIds = (page: Page) => page.result.current.balanceLines.map((line) => line.bookingId);

async function discard(page: Page) {
  act(() => {
    page.result.current.unconfirmed?.onDiscard();
  });
  await settle();
}

function expireKept() {
  vi.spyOn(Date, 'now').mockReturnValue(Date.now() + DAY + 1);
}

describe('discard', () => {
  it('puts the lines back once however often it is called', async () => {
    const { page } = await withKeptSale();
    const kept = page.result.current.unconfirmed;

    act(() => {
      kept?.onDiscard();
      kept?.onDiscard();
    });
    await settle();

    expect(loadCart('c1')).toEqual([{ productId: WATER.id, quantity: 2 }]);
  });

  it('does nothing while the sale is being retried', async () => {
    const { page } = await withKeptSale();
    const kept = page.result.current.unconfirmed;
    await retry(page, 2);

    act(() => {
      kept?.onDiscard();
    });
    await answer(1, 'ok');

    expect(loadCart('c1')).toEqual([]);
    expect(balanceIds(page)).toEqual([]);
  });
});

describe('a charge that cannot be sent', () => {
  it('fails at once while offline instead of pausing', async () => {
    const page = await createApp().open();
    add(page, WATER);
    onlineManager.setOnline(false);

    await charge(page, 1);
    await answer(0, 'unanswered');

    expect(page.result.current.isCharging).toBe(false);
    expect(page.result.current.unconfirmed?.itemCount).toBe(1);
  });

  it('leaves no block behind when no key can be made', async () => {
    const page = await createApp().open();
    add(page, WATER);
    vi.spyOn(crypto, 'randomUUID').mockImplementationOnce(() => {
      throw new Error('no key');
    });

    expect(() => {
      page.result.current.charge();
    }).toThrow('no key');

    expect(page.result.current.isCharging).toBe(false);
    await charge(page, 1);
  });
});

describe('after 24 h, when the backend has forgotten the key', () => {
  it('puts the lines back and says to check the sales, until dismissed', async () => {
    const app = createApp();
    await failAfterLeaving(app, 'unanswered');
    expireKept();

    const page = await app.open();

    await waitFor(() => {
      expect(lines(page)).toEqual([{ productId: WATER.id, quantity: 2 }]);
    });
    expect(balanceIds(page)).toEqual(['b1']);
    expect(page.result.current.unconfirmed).toBeNull();
    expect(page.result.current.expiredSaleNotice).toBe(true);
    act(() => {
      page.result.current.dismissExpiredSaleNotice();
    });
    expect(page.result.current.expiredSaleNotice).toBe(false);
  });

  it.each(['retry', 'charge'])('sends nothing on %s from a page left open', async (action) => {
    const { page } = await withKeptSale();
    add(page, BEER);
    expireKept();

    act(() => {
      if (action === 'retry') page.result.current.unconfirmed?.onRetry();
      else page.result.current.charge();
    });
    await settle();

    expect(requests).toHaveLength(1);
    expect(loadCart('c1')).toEqual([
      { productId: WATER.id, quantity: 2 },
      { productId: BEER.id, quantity: 1 },
    ]);
    expect(page.result.current.expiredSaleNotice).toBe(true);
  });
});

describe('returning lines that do not all fit', () => {
  it('gives the returned lines priority at the 50-line cap', () => {
    const others = Array.from({ length: 50 }, (_, i) => ({ productId: `x${String(i)}`, quantity: 1 }));
    saveCart('c1', others);
    const returned = { productId: WATER.id, quantity: 2 };

    putBack('c1', {
      key: 'k',
      userId: 'u',
      sessionId: null,
      createdAt: 0,
      request: { items: [], booking_payments: [], method: COUNTER_PAYMENT_METHODS[0] },
      lines: { products: [returned], balances: [] },
      setAside: true,
    });

    expect(loadCart('c1')).toHaveLength(50);
    expect(loadCart('c1')[0]).toEqual(returned);
  });

  it('says so when a quantity is trimmed', async () => {
    const { page } = await withKeptSale();
    add(page, WATER);
    act(() => {
      page.result.current.setCartLineQuantity(WATER.id, 1000);
    });

    await discard(page);

    expect(lines(page)).toEqual([{ productId: WATER.id, quantity: 1000 }]);
    expect(page.result.current.cartLimitNotice).toBe(true);
  });

  it('says so when a returned product is no longer active', async () => {
    const { app, page } = await withKeptSale();
    server.use(http.get('*/complexes/:complexId/products', () => HttpResponse.json({ products: [BEER] })));
    await act(async () => {
      await app.queryClient.refetchQueries({ queryKey: queryKeys.products.byComplexAll('c1') });
    });

    await discard(page);

    expect(lines(page)).toEqual([]);
    expect(page.result.current.droppedStaleNotice).toBe(true);
  });

  it('keeps the returned balance over a second one, and says so', async () => {
    const second = makeBalanceDue({ booking_id: 'b2', remaining: 100000 });
    due.bookings = [...due.bookings, second];
    const { page } = await withKeptSale();
    act(() => {
      page.result.current.addBalance(second);
    });

    await discard(page);

    expect(balanceIds(page)).toEqual(['b1']);
    expect(page.result.current.droppedBalancesNotice).toBe(true);
  });
});

describe('a retry that succeeds', () => {
  async function chargeWithNote() {
    const page = await createApp().open();
    add(page, WATER);
    act(() => {
      page.result.current.setNote('first');
    });
    await charge(page, 1);
    await answer(0, 'unanswered');
    return page;
  }

  it('keeps the note and method typed for the next cart', async () => {
    const page = await chargeWithNote();
    add(page, BEER);
    act(() => {
      page.result.current.setNote('next');
      page.result.current.setMethod(COUNTER_PAYMENT_METHODS[1]);
    });

    await retry(page, 2);
    await answer(1, 'ok');

    expect(page.result.current.saleResult).not.toBeNull();
    expect(page.result.current.note).toBe('next');
    expect(page.result.current.method).toBe(COUNTER_PAYMENT_METHODS[1]);
  });

  it('clears the note it sold, so it is not sent with the next sale', async () => {
    const page = await chargeWithNote();

    await retry(page, 2);
    await answer(1, 'ok');

    expect(page.result.current.note).toBe('');
  });
});
