import { parseHhMm } from '@/shared/lib/time';

const FALLBACK_OPEN_MIN = 8 * 60;

/**
 * The minute the calendar brings into view when it opens on a date.
 *
 * The grid draws all 24 hours, and opening it at 00:00 showed the owner an
 * empty block of night. A day opens at its opening time; today, once the club
 * is open, an hour before now on the hour, so the booking in progress and the
 * next ones are in view. A day with no schedule opens at 08:00, the seeded
 * opening time.
 */
export function initialScrollMinute({
  isToday,
  nowMin,
  openTime,
}: {
  isToday: boolean;
  nowMin: number | null;
  openTime: string | undefined;
}): number {
  const parsed = openTime ? parseHhMm(openTime) : null;
  const openMin = parsed ? parsed.hours * 60 + parsed.minutes : FALLBACK_OPEN_MIN;
  if (!isToday || nowMin === null) return openMin;
  const hourBeforeNow = Math.floor((nowMin - 60) / 60) * 60;
  return Math.max(openMin, hourBeforeNow);
}
