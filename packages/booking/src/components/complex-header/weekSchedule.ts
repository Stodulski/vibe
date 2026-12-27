import { BOOKING_MESSAGES } from '../../messages';
import type { Schedule } from '../../api/types';
import { DAY_NAMES, getTodayName } from './dayNames';

const t = BOOKING_MESSAGES;

/**
 * The week starts on Monday here, not on Sunday.
 *
 * `WEEKDAYS` is indexed by `Date.getDay()`, so it has to start on Sunday to
 * answer "what day is it". Nobody reads a venue's opening hours that way —
 * a list that opens on Sunday and closes on Saturday splits the weekend
 * across both ends of the block.
 */
const WEEK_ORDER = ['monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday'] as const;

export interface ScheduleRow {
  day: string;
  /** "Lunes". */
  label: string;
  /** "08:00 - 23:00", or the closed label. */
  hours: string;
  isToday: boolean;
}

function hoursOf(schedule: Schedule | undefined): string {
  if (!schedule || schedule.is_closed) return t.publicBooking.closed;
  return `${schedule.open_time} - ${schedule.close_time}`;
}

/**
 * The seven days, each on its own line, Monday first.
 *
 * Runs of identical days used to be merged into "Lunes a Miércoles". It reads
 * well and it is how opening hours are usually written, but it makes the
 * reader do the expansion: someone checking Wednesday has to notice they are
 * inside a range rather than find their own day. Seven labelled rows in two
 * columns cost no more space than five and are scanned, not parsed.
 */
/**
 * @param highlightDay Which row reads as "today" — pass the day name for the
 * date the person actually has open (`WeekScheduleList` reads it from the
 * URL's `?date=`) so the bolded row matches what they are looking at rather
 * than the calendar date. Defaults to the real today when omitted.
 */
export function buildWeekSchedule(schedules: Schedule[], highlightDay?: string): ScheduleRow[] {
  const target = highlightDay ?? getTodayName();

  return WEEK_ORDER.map((day) => ({
    day,
    label: DAY_NAMES[day] ?? day,
    hours: hoursOf(schedules.find((s) => s.day === day)),
    isToday: day === target,
  }));
}

/**
 * The hours the seven days share, or null when any day differs, is closed or is
 * missing. When they all match, the list shows one "Todos los días" row instead of
 * seven identical ones: there is no range to work out, so it keeps the reason the
 * days are never merged into ranges (see `buildWeekSchedule`), and the page stops
 * repeating the same seven lines on every club.
 */
export function sameHoursAllWeek(schedules: readonly Schedule[]): { open: string; close: string } | null {
  const days = WEEK_ORDER.map((day) => schedules.find((s) => s.day === day));
  const [first] = days;
  if (!first || first.is_closed) return null;
  const same = days.every(
    (s) => s !== undefined && !s.is_closed && s.open_time === first.open_time && s.close_time === first.close_time,
  );
  return same ? { open: first.open_time, close: first.close_time } : null;
}
