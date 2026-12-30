import { useMutation, useQueryClient, type MutateOptions, type QueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { useAuth } from '@/features/auth';
import { salesApi } from '../api/sales.api';
import { queryKeys } from '@/shared/lib/queryKeys';
import { ES_AR } from '@/shared/i18n/es_AR';
import { getHttpErrorMessage } from '@/shared/lib/utils';
import { isStillInProgress } from '@/shared/lib/idempotency';
import {
  endFlight,
  expireAttempt,
  isKept,
  hasBlockingAttempt,
  putBack,
  removeAttempt,
  saveAttempt,
  setAsideAttempt,
  settleSale,
  startFlight,
  useSaleAttempt,
  useSaleFlight,
  type SaleAttempt,
  type SaleLines,
} from '../lib/saleState';
import type { CreateSaleRequest, SaleCreateResponse } from '@/shared/types/api.types';

const t = ES_AR;

/** Statuses of a first send that answer without saying whether the sale can be recorded. */
const INCONCLUSIVE_STATUSES = [401, 408, 429];

/**
 * The only refusals that say anything about an earlier request under the same
 * key, because they come after the key was checked: the handler's 400, 409 and
 * 422, fresh or replayed. In the backend's order (`cmd/api/routes.go`,
 * `apiserver_guards.go`), 429 (rate limit), 403 (CSRF), 401 (auth) and 404
 * (complex guard) are all answered before the key is looked at.
 */
const AFTER_KEY_CHECK_STATUSES = [400, 409, 422];
const KEY_REUSED_DETAIL = 'this Idempotency-Key was already used for a different request';

/**
 * Whether the server said for certain that it did not record the sale. No
 * answer and any 5xx leave that open, and so does a first request still running.
 */
function isDefinitiveRefusal(error: unknown, isRetry: boolean): boolean {
  const { response, data } = error as { response?: { status?: number }; data?: { detail?: unknown } };
  const status = response?.status;
  if (status === undefined || status < 400 || status >= 500 || isStillInProgress(error)) return false;
  if (!isRetry) return !INCONCLUSIVE_STATUSES.includes(status);
  return AFTER_KEY_CHECK_STATUSES.includes(status) && data?.detail !== KEY_REUSED_DETAIL;
}

interface SaleVariables {
  /** Carried here, so a late answer never depends on the complex now selected. */
  complexId: string;
  attempt: SaleAttempt;
}

export type SaleCallbacks = MutateOptions<SaleCreateResponse, unknown, SaleVariables>;

/**
 * What an answer does, for a page that may be gone by then: resolve the stored
 * attempt and cart, then refetch what the sale touched.
 */
function saleOutcome(queryClient: QueryClient, onSold: ((request: CreateSaleRequest) => void) | undefined) {
  return {
    onSuccess: (_data: SaleCreateResponse, { complexId: soldFor, attempt: sent }: SaleVariables) => {
      removeAttempt(soldFor, sent.key);
      // Before the refetches, so no cart is reconciled against this sale. Lines
      // already set aside are not on the cart: whatever is there stays.
      if (!sent.setAside) settleSale(soldFor, sent.request);
      onSold?.(sent.request);
      void queryClient.invalidateQueries({ queryKey: queryKeys.products.byComplexAll(soldFor) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.current(soldFor) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.detailBase(soldFor) });
      if (sent.sessionId) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.sales.bySession(soldFor, sent.sessionId) });
      }
      // A balance collected here leaves the day's list and moves its booking
      // (collection status, payments) wherever the bookings screen shows it.
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.bookingsDue(soldFor) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.bookings.byComplex(soldFor) });
    },
    onError: (error: unknown, { complexId: soldFor, attempt: sent }: SaleVariables) => {
      // Before the refetches, for the same reason as above.
      if (isDefinitiveRefusal(error, sent.setAside)) {
        putBack(soldFor, sent);
        removeAttempt(soldFor, sent.key);
      } else {
        setAsideAttempt(soldFor);
      }
      toast.error(getHttpErrorMessage(error, t.cash.cartChargeError));
      // A race (the till closed between loading the screen and charging)
      // needs the current-session cache to fall out of the open view — same
      // reasoning as `useRestockProduct`'s own 409 handling.
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.current(soldFor) });
      // A 422 for an inactive or unknown product line needs the catalog
      // itself invalidated too, not just the session — `useSellCart`'s
      // render-time reconcile only drops a stale line (and shows its notice)
      // once `products` no longer contains it.
      void queryClient.invalidateQueries({ queryKey: queryKeys.products.byComplexAll(soldFor) });
      // A refused booking balance (changed, already paid, not payable) is
      // resolved by refetching the day's list; the sell page then drops the
      // line that no longer owes its amount.
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.bookingsDue(soldFor) });
    },
  };
}

/**
 * Sells a cart. `sessionId` is the currently open session (or `null` while it
 * hasn't loaded yet) — used only to target the right `sales.bySession`
 * invalidation; the sale itself always lands in whichever session is open on
 * the server at the moment the request is processed.
 *
 * Every charge is stored as an attempt with its own Idempotency-Key until the
 * server confirms or definitively refuses it. One that ends unconfirmed takes
 * its lines out of the cart, and while it is kept `mutate` does nothing: the
 * owner either `retry`s it, exactly as sent, or `discard`s it, which puts the
 * lines back.
 *
 * The stored cart is settled here, because these callbacks run even after the
 * page is gone. `onSold` also runs then; the dialog stays with the caller's
 * per-call `onSuccess`, which TanStack Query skips once the page left.
 */
export function useCreateSale(
  complexId: string,
  sessionId: string | null,
  onSold?: (request: CreateSaleRequest) => void,
) {
  const queryClient = useQueryClient();
  const userId = useAuth().user?.id ?? '';
  const attempt = useSaleAttempt(complexId, userId);
  const flight = useSaleFlight(complexId);

  const mutation = useMutation({
    // Changing with the complex detaches the per-call callbacks of the old sale.
    mutationKey: ['cash', 'sale', complexId],
    // Offline must fail as "no answer", not pause: a paused charge keeps the
    // in-flight block on if the query cache is cleared.
    networkMode: 'always',
    mutationFn: ({ complexId: soldFor, attempt: sent }: SaleVariables) =>
      salesApi.create(soldFor, sent.request, sent.key),
    ...saleOutcome(queryClient, onSold),
    onSettled: (_data, _error, { complexId: soldFor }) => {
      endFlight(soldFor);
    },
  });

  return {
    ...mutation,
    isPending: mutation.isPending || flight !== null,
    /** The kept sale to resolve; `null` while its first charge is still running. */
    unconfirmed: flight === 'charge' ? null : attempt,
    isRetrying: flight === 'retry',
    mutate: (request: CreateSaleRequest, callbacks?: SaleCallbacks, lines?: SaleLines) => {
      if (expireAttempt(complexId, userId) || hasBlockingAttempt(complexId, userId)) return;
      // Built before the flight starts, so a throw cannot leave the block on.
      const sent = {
        key: crypto.randomUUID(),
        userId,
        sessionId,
        createdAt: Date.now(),
        request,
        lines: lines ?? { products: [], balances: [] },
        setAside: false,
      };
      if (!startFlight(complexId, 'charge')) return;
      saveAttempt(complexId, sent);
      mutation.mutate({ complexId, attempt: sent }, callbacks);
    },
    retry: (kept: SaleAttempt, callbacks?: SaleCallbacks) => {
      if (expireAttempt(complexId, userId) || !isKept(complexId, kept.key)) return;
      setAsideAttempt(complexId);
      startFlight(complexId, 'retry');
      mutation.mutate({ complexId, attempt: { ...kept, setAside: true } }, callbacks);
    },
    discard: (kept: SaleAttempt) => {
      if (!isKept(complexId, kept.key)) return;
      setAsideAttempt(complexId);
      putBack(complexId, { ...kept, setAside: true });
      removeAttempt(complexId, kept.key);
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.bookingsDue(complexId) });
    },
  };
}
