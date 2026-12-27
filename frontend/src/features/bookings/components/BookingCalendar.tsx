import { ES_AR } from '@/shared/i18n/es_AR';
import { CourtTimeGrid } from './booking-calendar/CourtTimeGrid';
import { useBookingCalendarData } from './booking-calendar/useBookingCalendarData';
import type { ReactNode } from 'react';
import type { OnlineHold } from '../schemas/onlineHold.schema';
import type {
  Booking,
  BlockedSlot,
  CourtWithPrices,
  CourtEventBlock,
  FixedBlock,
  Schedule,
} from '@/shared/types/api.types';

const t = ES_AR;

// A stable empty list: a fresh `[]` per render would defeat the grid's memoised columns.
const NO_FIXED_BLOCKS: FixedBlock[] = [];
const NO_EVENT_BLOCKS: CourtEventBlock[] = [];
const NO_ONLINE_HOLDS: OnlineHold[] = [];

interface BookingCalendarProps {
  bookings: Booking[];
  blockedSlots: BlockedSlot[];
  /** Defaults to none: callers that do not draw fixed weekly bookings need not pass it. */
  fixedBlocks?: FixedBlock[] | undefined;
  /** Defaults to none: the hours open-play events ("canchas abiertas") hold. */
  eventBlocks?: CourtEventBlock[] | undefined;
  /** Defaults to none: the hours visitors are booking online, drawn as taken but not clickable. */
  onlineHolds?: OnlineHold[] | undefined;
  courts: CourtWithPrices[];
  date: string;
  schedules: Schedule[];
  /**
   * Ignored by the grid: an empty day still has its courts, and showing
   * their free time is the entire point. Kept in the signature because
   * `BookingContent` still passes it and its test asserts it's rendered.
   */
  emptyState?: ReactNode;
  onSelectBooking: (booking: Booking) => void;
  onCreateBooking: (prefill: { court_id: string; date: string; start_time: string }) => void;
  onSelectBlockedSlot?: ((slot: BlockedSlot) => void) | undefined;
  onSelectFixedBlock?: ((block: FixedBlock) => void) | undefined;
  onSelectEventBlock?: ((block: CourtEventBlock) => void) | undefined;
}

export function BookingCalendar({
  bookings,
  blockedSlots,
  fixedBlocks = NO_FIXED_BLOCKS,
  eventBlocks = NO_EVENT_BLOCKS,
  onlineHolds = NO_ONLINE_HOLDS,
  courts,
  date,
  schedules,
  onSelectBooking,
  onCreateBooking,
  onSelectBlockedSlot,
  onSelectFixedBlock,
  onSelectEventBlock,
}: BookingCalendarProps) {
  const data = useBookingCalendarData({ courts, date, schedules });

  if (data.isClosedToday) {
    return (
      <div className="border-border-subtle bg-bg-subtle flex items-center justify-center rounded-2xl border py-16">
        <p className="text-text-tertiary text-sm">{t.bookings.closedToday}</p>
      </div>
    );
  }

  return (
    <div>
      <CourtTimeGrid
        bookings={bookings}
        blockedSlots={blockedSlots}
        fixedBlocks={fixedBlocks}
        eventBlocks={eventBlocks}
        onlineHolds={onlineHolds}
        activeCourts={data.activeCourts}
        date={date}
        slots={data.slots}
        openTime={data.openTime}
        onSelectBooking={onSelectBooking}
        onCreateBooking={onCreateBooking}
        onSelectBlockedSlot={onSelectBlockedSlot}
        onSelectFixedBlock={onSelectFixedBlock}
        onSelectEventBlock={onSelectEventBlock}
      />
    </div>
  );
}
