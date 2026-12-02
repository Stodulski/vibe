import { useMemo, useState } from 'react';
import { format } from 'date-fns/format';
import { addDays } from 'date-fns/addDays';
import { differenceInCalendarDays } from 'date-fns/differenceInCalendarDays';
import { es } from 'date-fns/locale/es';
import { BOOKING_MESSAGES } from '../messages';
import type { Schedule } from '../api/types';
import { useLoadMoreOnScroll } from './date-selector/useLoadMoreOnScroll';
import { useAutoScrollToSelectedDate } from './date-selector/useAutoScrollToSelectedDate';
import { useDateStripKeyboardNav } from './date-selector/useDateStripKeyboardNav';
import { DateButton } from './date-selector/DateButton';
import { edgeFadeMask, useEdgeFade } from './date-selector/useEdgeFade';
import { lateNightGridDay, todayInVenueTz } from '../lib/venueDate';
import { useVenueNow } from '../hooks/useVenueNow';

const t = BOOKING_MESSAGES;

interface DateSelectorProps {
  selectedDate: Date;
  onDateSelect: (date: Date) => void;
  schedules: Schedule[];
}

export function DateSelector({ selectedDate, onDateSelect, schedules }: DateSelectorProps) {
  // The venue's today, not the browser's: the server and the hydrating client must agree.
  const now = useVenueNow();
  const today = useMemo(() => todayInVenueTz(now), [now]);
  // After midnight, last night's window can still be selling hours (a venue
  // open until 02:00 at 00:10): the strip then starts on that grid day, so
  // the rest of it is listed and bookable.
  const firstDay = useMemo(() => lateNightGridDay(now, schedules) ?? today, [now, schedules, today]);
  const [daysCount, setDaysCount] = useState(14);
  // A day chosen from elsewhere (a fully booked day's "next free day") can lie
  // past the strip's current end. The strip grows far enough to show it, so it
  // is on screen and the auto-scroll below can reach it.
  const selectedOffset = differenceInCalendarDays(selectedDate, firstDay) + 1;
  const visibleCount = Math.max(daysCount, selectedOffset);
  const days = useMemo(
    () => Array.from({ length: visibleCount }, (_, i) => addDays(firstDay, i)),
    [firstDay, visibleCount],
  );

  const scrollRef = useLoadMoreOnScroll(() => {
    setDaysCount((prev) => prev + 14);
  });
  useAutoScrollToSelectedDate(scrollRef, days, selectedDate);
  const mask = edgeFadeMask(useEdgeFade(scrollRef, days.length));
  const { buttonRefs, handleKeyDown } = useDateStripKeyboardNav(days, schedules, onDateSelect);

  return (
    <div className="w-full">
      <h2 className="text-text-primary mb-4 text-sm font-semibold first-letter:uppercase">
        {format(selectedDate, "EEE d 'de' MMM, yyyy", { locale: es })}
      </h2>
      <div
        ref={scrollRef}
        role="radiogroup"
        aria-label={t.publicBooking.dateStripLabel}
        // Below `lg` the strip runs to the screen edges (the margins cancel the
        // page gutter, the padding puts the first day back in line), so a day
        // cut in half sits at the edge of the phone, where it reads as "swipe
        // for more", not at the edge of the column, where it reads as broken.
        // Each edge fades out while more days lie past it.
        style={mask ? { maskImage: mask, WebkitMaskImage: mask } : undefined}
        className="scrollbar-none -mx-4 flex gap-3 overflow-x-auto scroll-px-4 px-4 pt-1 pb-3 sm:-mx-8 sm:scroll-px-8 sm:px-8 lg:mx-0 lg:scroll-px-1 lg:px-1"
      >
        {days.map((date, index) => (
          <DateButton
            key={date.toISOString()}
            ref={(el) => {
              buttonRefs.current[index] = el;
            }}
            date={date}
            today={today}
            selectedDate={selectedDate}
            schedules={schedules}
            onDateSelect={onDateSelect}
            onKeyDown={(event) => {
              handleKeyDown(event, index);
            }}
          />
        ))}
      </div>
    </div>
  );
}
