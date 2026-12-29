import { useState, type ReactNode } from 'react';
import { ComplexHeader } from '../../components/ComplexHeader';
import { ComplexLower } from '../../components/complex-header/ComplexLower';
import { DateSelector } from '../../components/DateSelector';
import { BOOKING_MESSAGES } from '../../messages';
import type { SelectedSlot } from '../../components/CourtSelector';
import type {
  AvailabilityData,
  CourtAvailability,
  CourtWithPrices,
  DurationMinutes,
  PublicComplex,
  Schedule,
  Sport,
} from '../../api/types';
import { CourtDirectory } from './CourtDirectory';
import { EventsSection } from '../../components/events/EventsSection';
import { eventRows } from '../../components/events/eventRows';
import { openPlayRows } from '../../components/events/openPlayAgendaModel';
import { agendaRows } from '../../components/tournaments/agendaModel';
import { useComplexEvents } from '../../hooks/useComplexEvents';
import { useComplexTournaments } from '../../hooks/useComplexTournaments';
import { OfflineBookingPanel } from './OfflineBookingPanel';
import { AvailabilitySection } from './AvailabilitySection';
import { BookingSteps } from './booking-steps/BookingSteps';
import { HoldExpiredNotice } from './HoldExpiredNotice';
import { SectionSwitch, type ComplexSection } from './SectionSwitch';
import type { EmptyDay } from './emptyDay';

interface ComplexPageContentProps {
  complex: PublicComplex;
  schedules: Schedule[];
  /** Every active court of the complex. Only the page of a complex without online booking lists them. */
  courts: CourtWithPrices[];
  mpConnected: boolean;
  selectedDate: Date;
  onDateSelect: (date: Date) => void;
  availableSports: Sport[];
  sportFilter: Sport | null;
  onSportFilterChange: (sport: Sport | null) => void;
  availLoading: boolean;
  /** True when `useAvailability` failed — a network drop or a 500, not "closed". */
  availError: boolean;
  onAvailRetry: () => void;
  /** True while a previous answer is still on screen and a new one is in flight. */
  availStale: boolean;
  availability: AvailabilityData | undefined;
  dateStr: string;
  filteredCourts: CourtAvailability[];
  selectedSlot: SelectedSlot | null;
  onSelectSlot: (slot: SelectedSlot) => void;
  /** With a selection when the tap that chose it also continues. */
  onContinue: (selection?: SelectedSlot) => void;
  /** A court was chosen and the page is holding it, or about to. */
  continuePending?: boolean | undefined;
  duration: DurationMinutes;
  /**
   * `null` until the visitor actually answers the duration question — unlike
   * `duration`, which is defaulted for the availability fetch. This is what
   * the duration dial starts on, so no option
   * renders as chosen before anything has been.
   */
  selectedDuration: DurationMinutes | null;
  onDurationChange: (duration: DurationMinutes) => void;
  /** The hour whose court question is open; lives in the URL with the rest. */
  pendingStartTime: string | null;
  onPendingStartTimeChange: (startTime: string | null) => void;
  /** Questions the URL already answered, so the steps open past them. */
  answeredFromUrl: { sport: boolean; duration: boolean };
  /** Why the grid of the selected day is empty, or `null` when it has courts to show. See `useEmptyDay`. */
  emptyDay: EmptyDay | null;
  /** Someone took the place a waitlist email sent the visitor to. See `waitlistNoticeApplies`. */
  waitlistTakenFirst?: boolean | undefined;
  /**
   * The invisible Turnstile widget whose token takes the hold on court pick.
   * Rendered under the hours, where an interactive challenge, when Cloudflare
   * asks for one, shows next to the tap that needs it.
   */
  challenge?: ReactNode;
}

/**
 * The public layout centres every one of its pages in `max-w-2xl` — 672px,
 * the right width for the confirm form and half the screen wasted on a grid
 * of times. Rather than change that cap for pages that need it narrow, this
 * one widens past it, and only where the room demonstrably exists: fixed
 * negative margins at each breakpoint, never a `vw` calculation that a
 * scrollbar can turn into horizontal scroll.
 */
const CONTENT_WIDTH = 'flex min-w-0 flex-1 flex-col lg:-mx-24 xl:-mx-40 2xl:-mx-64';

/**
 * The storefront: what a visitor sees before they have chosen anything.
 *
 * No step indicator. It used to open with one, fixed at step 1 of 3, which
 * announced that booking here takes three steps to someone who had not yet
 * decided to take the first. Progress belongs inside the form it measures —
 * confirm and pay still carry it.
 */
export function ComplexPageContent({
  complex,
  schedules,
  courts,
  mpConnected,
  selectedDate,
  onDateSelect,
  challenge,
  ...flow
}: ComplexPageContentProps) {
  // A complex that cannot be booked online is not shown the machinery for
  // booking online. It used to get all of it — date picker, sport filter and
  // every slot of every court, each one disabled — under a warning banner.
  // Nothing on that page could be acted on. It now says it does not book
  // online yet, with no contact to go around the page; the courts are listed
  // beneath it, read-only.
  if (!mpConnected) {
    return (
      <div className={CONTENT_WIDTH}>
        <ComplexHeader complex={complex} schedules={schedules} courts={courts} selectedDate={selectedDate} />
        <div className="mt-6 sm:mt-10">
          <OfflineBookingPanel />
        </div>
        <ComplexLower complex={complex} courts={courts} schedules={schedules} />
        <div className="mt-6 sm:mt-10">
          <CourtDirectory courts={courts} />
        </div>
      </div>
    );
  }

  return (
    <div className={CONTENT_WIDTH}>
      <ComplexHeader complex={complex} schedules={schedules} courts={courts} selectedDate={selectedDate} />

      <ComplexSections slug={complex.slug}>
        {/* The date frames everything below it: every question in the flow
            narrows the inventory inside one day, and this is the one that says
            which day. It is also what gets swept across most, so it never hides
            behind a step. */}
        <div className="mt-6 sm:mt-10">
          <DateSelector selectedDate={selectedDate} onDateSelect={onDateSelect} schedules={schedules} />
        </div>

        <div className="mt-6 space-y-4 sm:mt-10">
          <HoldExpiredNotice slug={complex.slug} />
          <BookingFlow {...flow} complex={complex} onDateSelect={onDateSelect} />
          {challenge}
        </div>
      </ComplexSections>

      {/* The services and the map come after the booking, where a phone shows
          them, so the markup order is the order a screen reader and the Tab
          key reach them too. The hour grid has no edge of its own, so a rule
          marks where the booking ends. */}
      <ComplexLower complex={complex} courts={courts} schedules={schedules} divided />
    </div>
  );
}

/**
 * The booking flow (`children`) and the complex's events, one at a time. A complex with
 * events gets two buttons, "Reservar" and "Eventos", and the page starts on booking; the
 * events are its open play and tournaments in one list, soonest first. A complex with no
 * events (none listed, still loading, or a failed read) shows the booking under a
 * "Reservas" heading and no buttons.
 */
function ComplexSections({ slug, children }: { slug: string; children: ReactNode }) {
  const { data: events } = useComplexEvents(slug);
  const { data: tournaments } = useComplexTournaments(slug);
  const [section, setSection] = useState<ComplexSection>('book');
  const rows = eventRows(openPlayRows(events ?? []), agendaRows(tournaments ?? []));

  if (rows.length === 0) {
    return (
      <>
        <h2 className="text-text-primary mt-6 text-xl font-bold sm:mt-10">{BOOKING_MESSAGES.publicBooking.bookingsTitle}</h2>
        {children}
      </>
    );
  }

  return (
    <>
      <div className="mt-6 sm:mt-10">
        <SectionSwitch section={section} onChange={setSection} />
      </div>
      {section === 'book' ? (
        children
      ) : (
        <div className="mt-6 sm:mt-10">
          <EventsSection rows={rows} slug={slug} />
        </div>
      )}
    </>
  );
}

type BookingFlowProps = Omit<
  ComplexPageContentProps,
  'schedules' | 'courts' | 'mpConnected' | 'selectedDate' | 'challenge'
>;

/** The questions and the hours. */
function BookingFlow({
  availableSports,
  sportFilter,
  onSportFilterChange,
  availLoading,
  availError,
  onAvailRetry,
  availStale,
  availability,
  dateStr,
  filteredCourts,
  selectedSlot,
  onSelectSlot,
  onContinue,
  continuePending,
  duration,
  selectedDuration,
  onDurationChange,
  pendingStartTime,
  onPendingStartTimeChange,
  answeredFromUrl,
  emptyDay,
  waitlistTakenFirst,
  complex,
  onDateSelect,
}: BookingFlowProps) {
  return (
    <BookingSteps
      availableSports={availableSports}
      sportFilter={sportFilter}
      onSportFilterChange={onSportFilterChange}
      duration={duration}
      selectedDuration={selectedDuration}
      onDurationChange={onDurationChange}
      answeredFromUrl={answeredFromUrl}
      timeAnswer={pendingStartTime}
      onEditTime={() => { onPendingStartTimeChange(null); }}
    >
      <AvailabilitySection
        isLoading={availLoading}
        isError={availError}
        onRetry={onAvailRetry}
        isStale={availStale}
        isOpen={availability?.is_open ?? false}
        dateStr={dateStr}
        courts={filteredCourts}
        selectedSlot={selectedSlot}
        onSelect={onSelectSlot}
        onContinue={onContinue}
        continuePending={continuePending}
        pendingStartTime={pendingStartTime}
        onPendingStartTimeChange={onPendingStartTimeChange}
        emptyDay={emptyDay}
        waitlistTakenFirst={waitlistTakenFirst}
        fullDay={{ slug: complex.slug, duration: selectedDuration, onSelectDate: onDateSelect }}
      />
    </BookingSteps>
  );
}
