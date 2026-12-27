import { Skeleton } from '@vibe/ui';
import { BOOKING_MESSAGES } from '../messages';

const t = BOOKING_MESSAGES;

/** Ticks drawn in the loading ruler: enough to fill a desktop row, all one height like the ruler's. */
const TICKS = 11;

/**
 * Mirrors `TimeRuler`: the question, the large hour and its price line, the
 * ruler of ticks, the hint and the button, at the same heights, so the page
 * does not jump when the hours arrive.
 */
export function SkeletonSlotGrid() {
  return (
    <div className="flex flex-col gap-4" role="status" aria-label={t.publicBooking.checkingAvailability}>
      <Skeleton className="mx-auto h-7 w-40" />
      <div className="flex h-[60px] flex-col items-center justify-between">
        <Skeleton className="h-9 w-48 rounded-lg" />
        <Skeleton className="h-4 w-36 rounded-full" />
      </div>
      {/* The ruler is `h-44` pulled up by `-mt-20` into the readout: 96px of its own. */}
      <div data-testid="ruler-skeleton" className="flex h-24 items-center justify-center gap-[3.25rem] overflow-hidden">
        {Array.from({ length: TICKS }, (_, index) => (
          <Skeleton key={index} className="h-12 w-0.5 shrink-0" />
        ))}
      </div>
      <Skeleton className="mx-auto h-4 w-40 rounded-full" />
      <Skeleton className="h-12 w-full rounded-full pointer-coarse:h-11" />
    </div>
  );
}
