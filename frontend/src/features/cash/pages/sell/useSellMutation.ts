import { useEffect, useRef } from 'react';
import { toast } from 'sonner';
import { ES_AR } from '@/shared/i18n/es_AR';
import { useCreateSale, type SaleCallbacks } from '../../hooks/useCreateSale';
import type { SaleLines } from '../../lib/saleState';
import type { CreateSaleRequest, SaleCreateResponse } from '@/shared/types/api.types';

/** Units of product plus booking balances. */
function countItems(request: CreateSaleRequest): number {
  const units = request.items.reduce((sum, item) => sum + (item.quantity ?? 0), 0);
  return units + (request.booking_payments?.length ?? 0);
}

/**
 * `useCreateSale` plus the notice for an abandoned sale: one whose page left
 * before the answer (unmounted, or moved to another complex) gets no
 * confirmation dialog, so a toast says it was recorded.
 */
export function useSellMutation(
  complexId: string | null,
  sessionId: string | null,
  retried: {
    onSuccess: (sold: CreateSaleRequest, data: SaleCreateResponse) => void;
    onError: (error: unknown, sent: SaleLines) => void;
  },
) {
  // Moves on when the page leaves; a sale remembers where it was sent from.
  const view = useRef(0);
  const sentFrom = useRef(new WeakMap<object, number>());

  useEffect(
    () => () => {
      view.current += 1;
    },
    [complexId],
  );

  const createSale = useCreateSale(complexId ?? '', sessionId, (request) => {
    if (sentFrom.current.get(request.items) !== view.current) toast.success(ES_AR.cash.cartChargeSuccess);
  });

  const kept = createSale.unconfirmed;

  return {
    isPending: createSale.isPending,
    mutate: (request: CreateSaleRequest, callbacks: SaleCallbacks, lines: SaleLines) => {
      sentFrom.current.set(request.items, view.current);
      createSale.mutate(request, callbacks, lines);
    },
    /** The kept sale as the cart shows it: how much it holds, and the two ways out. */
    unconfirmed: kept
      ? {
          itemCount: countItems(kept.request),
          method: kept.request.method,
          products: kept.lines.products,
          balances: kept.lines.balances,
          isRetrying: createSale.isRetrying,
          onRetry: () => {
            sentFrom.current.set(kept.request.items, view.current);
            createSale.retry(kept, {
              onSuccess: (data: SaleCreateResponse) => {
                retried.onSuccess(kept.request, data);
              },
              onError: (error: unknown) => {
                retried.onError(error, kept.lines);
              },
            });
          },
          onDiscard: () => {
            createSale.discard(kept);
          },
        }
      : null,
  };
}
