import { useEffect, useMemo, useState } from 'react';
import { useBookingsDue } from '../../hooks/useBookingsDue';
import { loadBalanceCart, saveBalanceCart } from '../../lib/cartStorage';
import {
  addBalanceLine,
  balancesTotal,
  reconcileBalances,
  removeBalanceLine,
  type BalanceLine,
} from '../../lib/balanceCart';
import { cartRevision, dismissSaleNotice, keptBookingIds, useCartRevision, useSaleNotice } from '../../lib/saleState';
import type { BalanceDue } from '@/shared/types/api.types';

/** Today's list as the sell page last received it. `stamp` changes on every refetch. */
export interface DueSnapshot {
  bookings: BalanceDue[];
  stamp: number;
}

/**
 * The day's list for the sell page: what to show, whether it is loading or
 * failed, and the snapshot `useSellBalances` reconciles the cart against.
 * Only fetched while a till is open (see `useBookingsDue`).
 */
export function useBalanceDue(complexId: string | null, sessionId: string | null) {
  const query = useBookingsDue(complexId, sessionId);
  const snapshot = useMemo<DueSnapshot | null>(
    () => (query.isSuccess ? { bookings: query.data.bookings, stamp: query.dataUpdatedAt } : null),
    [query.isSuccess, query.data, query.dataUpdatedAt],
  );

  return {
    list: {
      bookings: query.data?.bookings ?? [],
      isLoading: query.isLoading,
      isError: query.isError,
      refetch: () => {
        void query.refetch();
      },
    },
    snapshot,
  };
}

/** As `reconcileBalances`, but a booking of a kept sale leaving the list is not news. */
function reconcileCart(complexId: string, lines: BalanceLine[], bookings: BalanceDue[]) {
  const result = reconcileBalances(lines, bookings);
  const kept = keptBookingIds(complexId);
  const dropped = lines.some((line) => !result.lines.includes(line) && !kept.includes(line.bookingId));
  return { lines: result.lines, dropped };
}

interface BalancesState {
  lines: BalanceLine[];
  /** True when a reconcile dropped at least one line — the caller shows a one-time notice. */
  droppedNotice: boolean;
}

/**
 * The booking balances on the cart: tap-to-add from today's list, the
 * sessionStorage copy per complex, and reconciling against the list whenever
 * it loads or refetches. Split out of `useSellPage` the same way `useSellCart`
 * is, so neither function grows past this repo's `max-lines-per-function`.
 *
 * Loading and reconciling run during render, guarded by the complex and the
 * list's `stamp`: the same "adjust state during render on a tracked previous
 * value" shape `useSellCart` uses for its product lines. Nothing here waits
 * on an effect to change state; the effect only writes sessionStorage.
 */
export function useSellBalances(complexId: string | null, due: DueSnapshot | null) {
  const [state, setState] = useState<BalancesState>({ lines: [], droppedNotice: false });
  const [synced, setSynced] = useState<{ complexId: string | null; stamp: number | null }>({
    complexId: null,
    stamp: null,
  });

  // Of the complex whose lines are in state, not the selected one.
  const revision = useCartRevision(synced.complexId);
  const [seenRevision, setSeenRevision] = useState(0);
  const returnedDropped = useSaleNotice(complexId ?? '', 'balanceDropped');

  // A sale took lines off the stored cart, or put them back. Read it before any
  // reconcile, so the reconcile never reports a line this page sold.
  if (synced.complexId && revision !== seenRevision) {
    const stored = loadBalanceCart(synced.complexId);
    const { lines, dropped } =
      due && synced.complexId === complexId
        ? reconcileCart(complexId, stored, due.bookings)
        : { lines: stored, dropped: false };
    setSeenRevision(revision);
    setState((prev) => ({ lines, droppedNotice: prev.droppedNotice || dropped }));
  } else if (complexId && due && (synced.complexId !== complexId || synced.stamp !== due.stamp)) {
    const sameComplex = synced.complexId === complexId;
    const base = sameComplex ? state.lines : loadBalanceCart(complexId);
    const { lines, dropped } = reconcileCart(complexId, base, due.bookings);
    setSynced({ complexId, stamp: due.stamp });
    setState({ lines, droppedNotice: dropped || (sameComplex && state.droppedNotice) });
    if (!sameComplex) setSeenRevision(cartRevision(complexId));
  }

  // Persisting is a real effect: it mirrors the cart into sessionStorage. Only
  // once this complex's lines are in state, so an old complex's cart can
  // never be written under the new complex's key.
  useEffect(() => {
    if (!complexId || synced.complexId !== complexId) return;
    saveBalanceCart(complexId, state.lines);
  }, [complexId, synced.complexId, state.lines]);

  return {
    lines: state.lines,
    total: balancesTotal(state.lines),
    droppedNotice: state.droppedNotice || returnedDropped,
    dismissDroppedNotice: () => {
      setState((prev) => ({ ...prev, droppedNotice: false }));
      if (complexId) dismissSaleNotice(complexId, 'balanceDropped');
    },
    add: (booking: BalanceDue) => {
      setState((prev) => ({ ...prev, lines: addBalanceLine(prev.lines, booking) }));
    },
    remove: (bookingId: string) => {
      setState((prev) => ({ ...prev, lines: removeBalanceLine(prev.lines, bookingId) }));
    },
  };
}
