import { useEffect, useMemo, useRef } from 'react';
import { occupiesCourt } from '@/shared/lib/courtOccupancy';
import { getNowMinutesInBuenosAires } from './nowIndicator';
import { useTimelineColumns } from './useTimelineColumns';
import { useColumnScroller } from './useColumnScroller';
import { useColumnWidth } from './useColumnWidth';
import { useDragScroll } from '@/shared/hooks/useDragScroll';
import { cn } from '@/shared/lib/utils';
import { StickyCourtNames } from './StickyCourtNames';
import { GridBody } from './GridBody';
import { GridHourGutter } from './GridHourGutter';
import { GUTTER_CLASS, HEADER_HEIGHT_PX, minutesToPx } from './gridLayout';
import { initialScrollMinute } from './initialScroll';
import type { CSSProperties, ReactNode, RefObject } from 'react';
import type { Booking, BlockedSlot, CourtWithPrices, CourtEventBlock, FixedBlock } from '@/shared/types/api.types';
import type { CreateBookingPrefill } from './types';
import type { OnlineHold } from '../../schemas/onlineHold.schema';

/**
 * Vertical time grid: the whole day runs top-to-bottom in a left gutter, and
 * each court is a column — the classic court-booking layout, at every viewport
 * width. Columns share the width the grid has, never dropping below
 * `MIN_COLUMN_WIDTH_PX`; courts that don't fit at that floor are reached by
 * dragging the columns sideways.
 *
 * Renders at its natural full-day height with no vertical scroll container of
 * its own — the page's own scroll carries it instead of nesting a second
 * scrollbar. The horizontal scroller is the columns' alone: the hour gutter
 * sits outside it so the times stay put while the courts move.
 */
interface CourtTimeGridProps {
  bookings: Booking[];
  blockedSlots: BlockedSlot[];
  fixedBlocks: FixedBlock[];
  eventBlocks: CourtEventBlock[];
  onlineHolds: OnlineHold[];
  activeCourts: CourtWithPrices[];
  date: string;
  slots: string[];
  /** The day's opening time, where the grid opens; undefined without a schedule. */
  openTime?: string | undefined;
  onSelectBooking: (booking: Booking) => void;
  onCreateBooking: (prefill: CreateBookingPrefill) => void;
  onSelectBlockedSlot?: ((slot: BlockedSlot) => void) | undefined;
  onSelectFixedBlock?: ((block: FixedBlock) => void) | undefined;
  onSelectEventBlock?: ((block: CourtEventBlock) => void) | undefined;
}

/**
 * A block means "this court is taken", so the rule is exactly the one
 * `isSlotOccupied` uses for free slots (`occupiesCourt`): everything but a
 * cancellation or a no-show. Any
 * other filter here would let a slot show as free while a booking still
 * holds it — or the reverse — with the two disagreeing on the same screen.
 */
function useGridColumns(input: Parameters<typeof useTimelineColumns>[0]) {
  const { bookings } = input;
  const occupyingBookings = useMemo(() => bookings.filter(occupiesCourt), [bookings]);
  return useTimelineColumns({ ...input, bookings: occupyingBookings });
}

function HourGutterColumn() {
  return (
    <div className={GUTTER_CLASS}>
      {/* Pushes the gutter past the court names so its hours line up with
          the grid rows rather than with the header. */}
      <div style={{ height: `${String(HEADER_HEIGHT_PX)}px` }} />
      <GridHourGutter />
    </div>
  );
}

/**
 * An invisible mark at the minute the grid should open on, brought into view
 * whenever the date changes. `scroll-mt-28` clears the app bar and the sticky
 * court names (`top-16` plus the header row) so the hour lands just below them.
 */
function ScrollAnchor({
  date,
  nowMin,
  openTime,
}: {
  date: string;
  nowMin: number | null;
  openTime: string | undefined;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const minute = initialScrollMinute({ isToday: nowMin !== null, nowMin, openTime });
  useEffect(() => {
    ref.current?.scrollIntoView({ block: 'start' });
    // Once per date: moving the view on every re-render would fight the owner's own scrolling.
  }, [date]);
  return (
    <div
      ref={ref}
      aria-hidden="true"
      data-testid="grid-scroll-anchor"
      className="pointer-events-none absolute left-0 h-px w-px scroll-mt-28"
      style={{ top: `${String(HEADER_HEIGHT_PX + minutesToPx(minute))}px` }}
    />
  );
}

function DragSurface({
  scrollRef,
  dragging,
  dragHandlers,
  children,
}: {
  scrollRef: RefObject<HTMLDivElement | null>;
  dragging: boolean;
  dragHandlers: ReturnType<typeof useDragScroll>['dragHandlers'];
  children: ReactNode;
}) {
  return (
    <div
      ref={scrollRef}
      {...dragHandlers}
      data-dragging={dragging ? '' : undefined}
      // `data-scrollable` (written by useColumnScroller) gates both cursors:
      // a hand over a grid already showing every court promises a drag that
      // cannot move. `data-dragging` gates `.drag-surface`'s child override
      // in globals.css, so slots keep their own pointer at rest and only
      // stop arguing about the cursor once a drag is actually under way.
      className={cn(
        'drag-surface scrollbar-none overflow-x-auto select-none',
        dragging ? 'data-scrollable:cursor-grabbing' : 'data-scrollable:cursor-grab',
      )}
    >
      {children}
    </div>
  );
}

export function CourtTimeGrid({
  bookings,
  blockedSlots,
  fixedBlocks,
  eventBlocks,
  onlineHolds,
  activeCourts,
  date,
  slots,
  openTime,
  onSelectBooking,
  onCreateBooking,
  onSelectBlockedSlot,
  onSelectFixedBlock,
  onSelectEventBlock,
}: CourtTimeGridProps) {
  const columns = useGridColumns({ activeCourts, bookings, blockedSlots, fixedBlocks, eventBlocks, onlineHolds });
  const nowMin = getNowMinutesInBuenosAires(date);
  const { ref, trackRef, frameRef } = useColumnScroller();
  const { dragging, dragHandlers } = useDragScroll(ref);

  // One measurement of the plot area feeds the header cells, the grid's total
  // width, every column and the duration menu's anchor — they are all
  // positioned by column index, so a second opinion on the width would open
  // the menu over the wrong court.
  const { attachFrame, columnWidth } = useColumnWidth(frameRef, columns.length);

  return (
    // Full bleed to the right on a phone: `-mr-3` cancels the shell's own
    // `px-3` (AppShell.tsx), so the columns and their edge fade reach the side
    // of the screen instead of stopping a gutter short of it. On a phone the
    // grid is the page, and a strip of padding there reads as the grid ending.
    // Only below `sm`, where that padding is 3 — from `sm` up the page's own
    // margins are worth keeping and there is room to spare.
    <div className="relative -mr-3 flex sm:mr-0">
      <HourGutterColumn />

      {/* No padding on either side any more. Both edges were lanes for the
          arrow shortcuts, and the columns now run to the full width they have.
          The left lane was the one that pushed the hour labels a column's width
          away from the grid they label. */}
      {/* The fades start below the court names: they mark the grid as cut off,
          and a green wash over a court's own label reads as the label's colour
          rather than as an edge. */}
      <div
        ref={attachFrame}
        className="scroll-edges relative min-w-0 flex-1"
        style={{ '--scroll-edge-top': `${String(HEADER_HEIGHT_PX)}px` } as CSSProperties}
      >
        <ScrollAnchor date={date} nowMin={nowMin} openTime={openTime} />
        <StickyCourtNames columns={columns} trackRef={trackRef} columnWidth={columnWidth} />

        <DragSurface scrollRef={ref} dragging={dragging} dragHandlers={dragHandlers}>
          <GridBody
            columns={columns}
            columnWidth={columnWidth}
            date={date}
            bookings={bookings}
            blockedSlots={blockedSlots}
            fixedBlocks={fixedBlocks}
            eventBlocks={eventBlocks}
            onlineHolds={onlineHolds}
            slots={slots}
            nowMin={nowMin}
            onSelectBooking={onSelectBooking}
            onCreateBooking={onCreateBooking}
            onSelectBlockedSlot={onSelectBlockedSlot}
            onSelectFixedBlock={onSelectFixedBlock}
            onSelectEventBlock={onSelectEventBlock}
          />
        </DragSurface>
      </div>
    </div>
  );
}
