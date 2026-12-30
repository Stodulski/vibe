import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { bookingsApi } from '../api/bookings.api';
import { queryKeys } from '@/shared/lib/queryKeys';
import { settleRefresh } from '@/shared/hooks/settleRefresh';
import { invalidateBookingSideEffects } from '@/shared/lib/bookingInvalidation';
import { ES_AR } from '@/shared/i18n/es_AR';
import { getHttpErrorMessage, getHttpStatus } from '@/shared/lib/utils';
import { isFixedBookingConflict, isOpenPlayEventConflict, isTournamentMatchConflict } from '@/features/courts';
import { useIdempotentMutation, type WithAttemptKey } from '@/shared/lib/idempotency';
import type { CreateBookingRequest } from '@/shared/types/api.types';

export function useCreateBooking(complexId: string) {
  const t = ES_AR;
  const queryClient = useQueryClient();

  return useIdempotentMutation({
    // `attemptKey` is destructured out so it reaches the header and not the
    // JSON body, which the backend validates against its OpenAPI spec.
    mutationFn: ({ attemptKey, ...data }: WithAttemptKey<CreateBookingRequest>) =>
      bookingsApi.create(complexId, data, attemptKey),
    onSuccess: () => {
      const grid = queryClient.invalidateQueries({ queryKey: queryKeys.bookings.byComplex(complexId) });
      // A counter payment can come in the same call, and the client may be new.
      void invalidateBookingSideEffects(queryClient, complexId, ['cash', 'clients']);
      toast.success(t.bookings.createSuccess);
      // The dialog closes onto the grid, so it waits for the grid.
      return settleRefresh(grid);
    },
    onError: (error: unknown) => {
      if (isFixedBookingConflict(error)) {
        toast.error(t.bookings.createError, { description: t.bookings.series.slotTaken });
        return;
      }
      if (isOpenPlayEventConflict(error)) {
        toast.error(t.bookings.createError, { description: t.bookings.openPlayEventSlotTaken });
        return;
      }
      if (isTournamentMatchConflict(error)) {
        toast.error(t.bookings.createError, { description: t.bookings.tournamentMatchSlotTaken });
        return;
      }
      if (getHttpStatus(error) === 409) {
        // The server now refuses several distinct slot problems (no price
        // configured, outside schedule, closed that day, etc.) as English
        // prose with no code attached — see internal/bookings/grid.go and
        // create.go in backend. The client can't map prose to Spanish
        // without string-matching sentences that may be reworded any time,
        // so it owns the headline and surfaces the server's sentence
        // verbatim as detail instead of guessing which case happened.
        toast.error(t.bookings.createError, {
          description: getHttpErrorMessage(error, t.bookings.slotOccupied),
        });
        return;
      }
      toast.error(getHttpErrorMessage(error, t.bookings.createError));
    },
  });
}
