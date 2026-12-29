import { expect, vi } from 'vitest';
import { renderHook, waitFor, act } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createElement } from 'react';
import { http, HttpResponse } from 'msw';
import { server } from '@/test/msw/server';
import { queryKeys } from '@/shared/lib/queryKeys';
import {
  makeBalanceDue,
  makeCashSession,
  makeProduct,
  makeSale,
  makeSaleBookingPayment,
  makeUser,
} from '@/test/factories';
import { useSelectedComplex } from '@/features/complex/hooks/useSelectedComplex';
import { useSellPage } from './useSellPage';
import { resetSaleState } from '../../lib/saleState';

export const WATER = makeProduct({ id: 'p1', name: 'Agua', price: 100000, active: true });
export const BEER = makeProduct({ id: 'p2', name: 'Cerveza', price: 200000, active: true });
const BOOKING = makeBalanceDue({ booking_id: 'b1', remaining: 350000 });
const USER = makeUser();

type Outcome = 'ok' | 'refused' | 'server-error' | 'unanswered' | { status: number; body?: Record<string, unknown> };

interface SaleRequest {
  key: string | null;
  body: string;
  answer: (outcome: Outcome) => void;
}

/** Every sale request waits until the test answers it. Emptied by `setUpServer`. */
export const requests: SaleRequest[] = [];
/** What the day's list answers; a test may empty it. */
export const due = { bookings: [BOOKING] };

export function select(complexId: string) {
  vi.mocked(useSelectedComplex).mockReturnValue({
    complex: { id: complexId },
    selectedComplexId: complexId,
  } as unknown as ReturnType<typeof useSelectedComplex>);
}

export function setUpServer() {
  vi.clearAllMocks();
  resetSaleState();
  requests.length = 0;
  due.bookings = [BOOKING];
  select('c1');
  server.use(
    http.get('*/auth/me', () => HttpResponse.json({ user: USER, csrf_token: 'csrf', pending_email: null })),
    http.get('*/complexes/:complexId/cash-session', () =>
      HttpResponse.json({
        cash_session: makeCashSession(),
        summary: {
          opening_cash: 0,
          expected_cash: 0,
          cash_manual_refunds: 0,
          movement_totals: [],
          booking_payments: [],
          manual_refunds: [],
        },
      }),
    ),
    http.get('*/complexes/:complexId/products', () => HttpResponse.json({ products: [WATER, BEER] })),
    http.get('*/complexes/:complexId/cash/bookings-due', () =>
      HttpResponse.json({ date: '2026-12-29', bookings: due.bookings }),
    ),
    http.post('*/complexes/:complexId/sales', async ({ request }) => {
      const body = await request.text();
      const outcome = await new Promise<Outcome>((answer) => {
        requests.push({ key: request.headers.get('Idempotency-Key'), body, answer });
      });
      if (outcome === 'unanswered') return HttpResponse.error();
      if (typeof outcome === 'object') {
        return HttpResponse.json(outcome.body ?? { title: 'no' }, { status: outcome.status });
      }
      if (outcome === 'refused') return HttpResponse.json({ title: 'no' }, { status: 422 });
      if (outcome === 'server-error') return HttpResponse.json({ title: 'down' }, { status: 502 });
      return HttpResponse.json(
        { sale: makeSale(), stock_warnings: [], booking_payments: [makeSaleBookingPayment()] },
        { status: 201 },
      );
    }),
  );
}

/** One app: the query cache outlives the sell page, which mounts and unmounts. */
export function createApp(userId = USER.id) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: 0 } } });
  const signIn = () => {
    queryClient.setQueryData(queryKeys.auth.me, { user: { ...USER, id: userId }, pendingEmail: null });
  };
  signIn();
  const wrapper = ({ children }: { children: React.ReactNode }) =>
    createElement(QueryClientProvider, { client: queryClient }, children);
  const open = async () => {
    const page = renderHook(() => useSellPage(), { wrapper });
    await waitFor(() => {
      expect(page.result.current.visibleProducts).toHaveLength(2);
      expect(page.result.current.balanceDue.isLoading).toBe(false);
    });
    return page;
  };
  return { open, queryClient, signIn };
}

export type Page = Awaited<ReturnType<ReturnType<typeof createApp>['open']>>;

export async function charge(page: Page, sent: number) {
  act(() => {
    page.result.current.charge();
  });
  await waitFor(() => {
    expect(requests).toHaveLength(sent);
  });
}

export async function retry(page: Page, sent: number) {
  act(() => {
    page.result.current.unconfirmed?.onRetry();
  });
  await waitFor(() => {
    expect(requests).toHaveLength(sent);
  });
}

export async function settle() {
  await act(async () => {
    // Let the response reach the mutation and React Query flush its notifications.
    await new Promise((resolve) => setTimeout(resolve, 50));
  });
}

export async function answer(index: number, outcome: Outcome) {
  requests[index]?.answer(outcome);
  await settle();
}

/** A press that must not send anything: give a wrong request the time to arrive. */
export async function pressCharge(page: Page) {
  act(() => {
    page.result.current.charge();
  });
  await settle();
}

export function add(page: Page, ...products: (typeof WATER)[]) {
  act(() => {
    products.forEach((product) => {
      page.result.current.addProduct(product);
    });
  });
}

export function addWaterAndBooking(page: Page) {
  add(page, WATER, WATER);
  act(() => {
    page.result.current.addBalance(BOOKING);
  });
}

/** Charges two waters and the booking, leaves, and gets `outcome` back. */
export async function failAfterLeaving(app: ReturnType<typeof createApp>, outcome: Outcome) {
  const page = await app.open();
  addWaterAndBooking(page);
  await charge(page, 1);
  page.unmount();
  await answer(0, outcome);
}
