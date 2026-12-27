import { useCourts } from '@/features/courts';
import { useSchedules } from '@/features/complex';
import type { Complex } from '@/shared/types/api.types';

/**
 * Whether `ProfileChecklist` still waits for its first answer from courts and
 * opening hours. A failed query counts as answered: it must not hold the page,
 * and `isFetched` stays true while it refetches, so the checklist mounting
 * cannot send the page back to its skeleton.
 */
export function useProfileChecklistLoading(complex: Complex | null): boolean {
  const courts = useCourts(complex?.id ?? null);
  const schedules = useSchedules(complex?.id ?? '', complex?.slug);
  return [courts, schedules].some((query) => query.isLoading && !query.isFetched);
}
