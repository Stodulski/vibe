import { timeToMinutes } from '@/shared/lib/time';
import type { Schedule } from '@/shared/types/api.types';

export interface SlotGroups {
  inHours: string[];
  outsideHours: string[];
}

/**
 * The day's start times split into those inside its opening hours and the
 * rest. The owner path deliberately allows any time (a match after closing),
 * so nothing is dropped; the day's own hours just come first, instead of a
 * list that opened at 00:00. With no schedule for the day, or a closed one,
 * there is nothing to split by and the list stays as it was.
 */
export function splitByOpeningHours(
  slots: string[],
  schedule: Pick<Schedule, 'open_time' | 'close_time' | 'is_closed'> | undefined,
): SlotGroups {
  if (!schedule || schedule.is_closed) return { inHours: slots, outsideHours: [] };
  const open = timeToMinutes(schedule.open_time);
  const close = timeToMinutes(schedule.close_time);
  const inHours: string[] = [];
  const outsideHours: string[] = [];
  for (const slot of slots) {
    const min = timeToMinutes(slot);
    (min >= open && min < close ? inHours : outsideHours).push(slot);
  }
  return { inHours, outsideHours };
}
