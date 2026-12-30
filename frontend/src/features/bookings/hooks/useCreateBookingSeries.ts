import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { bookingSeriesApi } from '../api/bookingSeries.api';
import { seriesConflictsFrom } from '../lib/seriesConflicts';
import { queryKeys } from '@/shared/lib/queryKeys';
import { settleRefresh } from '@/shared/hooks/settleRefresh';
import { invalidateBookingSideEffects } from '@/shared/lib/bookingInvalidation';
import { ES_AR } from '@/shared/i18n/es_AR';
import { getHttpErrorMessage } from '@/shared/lib/utils';
import { useIdempotentMutation, type WithAttemptKey } from '@/shared/lib/idempotency';
import type { CreateBookingSeriesRequest } from '@/shared/types/api.types';

const t = ES_AR;

export function useCreateBookingSeries(complexId: string) {
  const queryClient = useQueryClient();

  return useIdempotentMutation({
    // `attemptKey` goes to the header, never the body (see `useCreateBooking`).
    mutationFn: ({ attemptKey, ...data }: WithAttemptKey<CreateBookingSeriesRequest>) =>
      bookingSeriesApi.create(complexId, data, attemptKey),
    onSuccess: ({ series, skipped }) => {
      // No bookings come back to count: the series holds its dates as blocks.
      const grid = [
        queryClient.invalidateQueries({ queryKey: queryKeys.bookings.byComplex(complexId) }),
        queryClient.invalidateQueries({ queryKey: queryKeys.courts.blockedSlotsBase(complexId) }),
      ];
      // Its occurrences are bookings of its client, today's among them.
      void invalidateBookingSideEffects(queryClient, complexId, ['cash', 'clients']);
      const weekday = t.bookings.series.weekdaysPlural[series.weekday] ?? '';
      toast.success(t.bookings.series.createSuccess(weekday, series.start_time.slice(0, 5), skipped.length));
      return settleRefresh(...grid);
    },
    onError: (error: unknown) => {
      // The dates are listed in the modal itself, with the choice to skip them.
      if (seriesConflictsFrom(error).length > 0) return;
      toast.error(getHttpErrorMessage(error, t.bookings.series.createError));
    },
  });
}
