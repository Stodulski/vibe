import { useNavigate } from 'react-router-dom';
import { usePageTitle } from '@/shared/hooks/usePageTitle';
import { useSelectedComplex } from '@/features/complex';
import { ES_AR } from '@/shared/i18n/es_AR';
import { useBookingsPage } from './bookings/useBookingsPage';
import { UnscheduledMatchesNotice } from '../components/UnscheduledMatchesNotice';
import { BookingContent } from './bookings/BookingContent';
import { BookingsPageHeader } from './bookings/BookingsPageHeader';
import { DateNavStrip } from './bookings/DateNavStrip';
import { BookingsPageModals } from './bookings/BookingsPageModals';
import { useBlockSlotSection } from './bookings/useBlockSlotSection';
import { DATE_NAV_SECTION_CLASS } from './bookings/bookingsLayout';
import { eventBlockPath } from './bookings/eventBlockPath';

const t = ES_AR;

export default function BookingsPage() {
  usePageTitle(t.bookings.title);
  const { selectedComplexId } = useSelectedComplex();

  // Guarded here so `useBookingsPage`/`useBlockSlotSection` below only ever
  // mount once there's a real complex id — they take `complexId: string`,
  // not `string | null`, so there's no `?? ''` type-level fallback to hide
  // behind.
  if (!selectedComplexId) return null;

  return <BookingsPageContent complexId={selectedComplexId} />;
}

function BookingsPageContent({ complexId }: { complexId: string }) {
  const state = useBookingsPage(complexId);
  const blockSlot = useBlockSlotSection(complexId);
  const navigate = useNavigate();

  return (
    <div>
      <BookingsPageHeader
        isPast={state.isPast}
        hasCourts={state.courts.length > 0}
        onBlockSlot={() => {
          blockSlot.setBlockOpen(true);
        }}
        onCreateBooking={state.handleOpenCreate}
      />

      {/* A rule does what the strip's card used to: mark where picking a day
          ends and reading that day begins. Padding above it and margin below
          keep the same air on both sides of the line. */}
      <DateNavSection state={state} />

      {/* Content */}
      <div>
        <UnscheduledMatchesNotice complexId={complexId} date={state.selectedDate} />
        <BookingContent
          isLoading={state.isLoading}
          isError={state.isError}
          isStale={state.isStale}
          onRetry={() => state.refetch()}
          filteredBookings={state.bookings}
          blockedSlots={state.blockedSlots}
          fixedBlocks={state.fixedBlocks}
          eventBlocks={state.eventBlocks}
          onlineHolds={state.onlineHolds}
          isPast={state.isPast}
          selectedDate={state.selectedDate}
          courts={state.courts}
          schedules={state.schedules}
          onSelectBooking={state.handleSelectBooking}
          onCreateFromSlot={state.handleCreateFromSlot}
          onOpenCreate={state.handleOpenCreate}
          onSelectBlockedSlot={blockSlot.setSelectedSlot}
          onSelectFixedBlock={blockSlot.setSelectedFixedBlock}
          onSelectEventBlock={(block) => {
            void navigate(eventBlockPath(block));
          }}
        />
      </div>

      <BookingsPageModals state={state} blockSlot={blockSlot} selectedComplexId={complexId} />
    </div>
  );
}

/** The day picker, ruled off from the day it shows. */
function DateNavSection({ state }: { state: ReturnType<typeof useBookingsPage> }) {
  return (
    <div className={DATE_NAV_SECTION_CLASS}>
      <DateNavStrip
        selectedDate={state.selectedDate}
        dateLabel={state.dateLabel}
        isToday={state.isToday}
        calendarOpen={state.calendarOpen}
        onCalendarOpenChange={state.setCalendarOpen}
        onDateSelect={state.setSelectedDate}
        onPrevDay={state.handlePrevDay}
        onNextDay={state.handleNextDay}
        onGoToToday={state.handleGoToToday}
      />
    </div>
  );
}
