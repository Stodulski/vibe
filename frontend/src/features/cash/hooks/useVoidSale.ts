import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { salesApi } from '../api/sales.api';
import { queryKeys } from '@/shared/lib/queryKeys';
import { ES_AR } from '@/shared/i18n/es_AR';
import { getHttpErrorMessage } from '@/shared/lib/utils';
import { useIdempotentMutation, type WithAttemptKey } from '@/shared/lib/idempotency';
import type { VoidSaleRequest } from '@/shared/types/api.types';

const t = ES_AR;

/**
 * Voids one entry of the currently open session's sales list (the only entries this screen ever lists —
 * see `useSales`): a product sale, or a checkout that collected booking balances, which gives each booking
 * its balance back.
 */
export function useVoidSale(complexId: string, sessionId: string) {
  const queryClient = useQueryClient();

  return useIdempotentMutation({
    mutationFn: ({ saleId, attemptKey, ...data }: WithAttemptKey<VoidSaleRequest & { saleId: string }>) =>
      salesApi.void(complexId, saleId, data, attemptKey),
    onSuccess: () => {
      toast.success(t.cash.saleVoidSuccess);
      void queryClient.invalidateQueries({ queryKey: queryKeys.sales.bySession(complexId, sessionId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.products.byComplexAll(complexId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.current(complexId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.detailBase(complexId) });
      // A voided balance puts its booking back on today's list of balances due
      // and moves its collection status wherever the bookings screen shows it.
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.bookingsDue(complexId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.bookings.byComplex(complexId) });
    },
    onError: (error: unknown) => {
      // 409: no session open, or this sale (or its income movement) was
      // already voided — any of these means the list shown is stale, same
      // "toast + refetch" shape as `useVoidCashMovement`'s own 409 handling.
      void queryClient.invalidateQueries({ queryKey: queryKeys.sales.bySession(complexId, sessionId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.current(complexId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.cash.bookingsDue(complexId) });
      toast.error(getHttpErrorMessage(error, t.cash.saleVoidError));
    },
  });
}
