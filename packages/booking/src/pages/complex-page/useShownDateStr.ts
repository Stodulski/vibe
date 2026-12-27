import { useQueryClient } from '@tanstack/react-query';
import { queryKeys } from '../../lib/queryKeys';
import { AVAILABILITY_STALE_MS } from '../../lib/availability';
import type { DurationMinutes } from '../../api/types';

/**
 * The day whose availability is asked for. It follows the debounced day, so
 * quick taps do not each send a request, except for a day already cached and
 * fresh, which needs no request and so shows at once.
 */
export function useShownDateStr(
  slug: string,
  dateStr: string,
  debouncedDateStr: string,
  duration: DurationMinutes,
): string {
  const client = useQueryClient();
  const cached = client
    .getQueryCache()
    .find({ queryKey: queryKeys.availability.bySlugAndDate(slug, dateStr, duration), exact: true });
  return cached && !cached.isStaleByTime(AVAILABILITY_STALE_MS) ? dateStr : debouncedDateStr;
}
