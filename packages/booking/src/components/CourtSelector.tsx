import { useEffect, useMemo, useRef } from 'react';
import { cn } from '@vibe/ui';
import { useHasChanged } from '../hooks/useHasChanged';
import { BOOKING_MESSAGES } from '../messages';
import type { CourtAvailability } from '../api/types';
import { TimeRuler } from './court-selector/TimeRuler';
import { CourtQuestion } from './court-selector/CourtQuestion';
import { useCourtSelectorState } from './court-selector/useCourtSelectorState';
import { buildRulerHours } from './court-selector/rulerHours';
import { buildTimeOptions, type CourtAtTime, type TimeOption } from './court-selector/timeOptions';
import type { SelectedSlot } from './court-selector/types';

export type { SelectedSlot } from './court-selector/types';

const t = BOOKING_MESSAGES;

/** The URL fragment "Cambiar horario" adds so the hours grid scrolls into view. */
export const HOURS_ANCHOR = '#horarios';

interface CourtSelectorProps {
  courts: CourtAvailability[];
  /** The day shown (YYYY-MM-DD), so a taken hour that already began reads as past and is left off the ruler. */
  date?: string;
  /** The complex, so a taken hour can ask to be told when it frees. */
  slug?: string;
  selected: SelectedSlot | null;
  onSelect: (selection: SelectedSlot) => void;
  /**
   * Off to confirm. Called with the selection when the tap that chose a court
   * is also the tap that continues, so the page does not have to read a
   * selection it has not stored yet.
   */
  onContinue: (selection?: SelectedSlot) => void;
  /** The chosen court is on its way to the confirm page. */
  continuePending?: boolean | undefined;
  /**
   * The hour whose court question is open, held by the page rather than here
   * so the page can show it as a crumb next to the sport and duration. Held
   * as a time rather than as the option object: availability refetches on its
   * own — a duration change, a new date, someone else booking — and a stored
   * object would keep rendering the courts that were free a minute ago.
   */
  pendingStartTime: string | null;
  onPendingStartTimeChange: (startTime: string | null) => void;
}

/**
 * The page opens at the top, a header and a date strip away from the question,
 * so it is brought into view once when the URL already answered it: an hour
 * chosen before (the browser's back) reopens its court question, and
 * `#horarios` ("Cambiar horario" on the confirm page) asks for the hours. An
 * hour tapped on this page is already where the person looks.
 */
function useShownWhenRestored(hourRestored: boolean) {
  const questionRef = useRef<HTMLDivElement>(null);
  const restoredOnMount = useRef(hourRestored || window.location.hash === HOURS_ANCHOR);
  useEffect(() => {
    if (!restoredOnMount.current) return;
    // Cleared inside the frame, not before it: under StrictMode the effect
    // runs twice and the first frame is cancelled, so the second run must
    // still find the flag set.
    const frame = requestAnimationFrame(() => {
      restoredOnMount.current = false;
      questionRef.current?.scrollIntoView({ block: 'start' });
    });
    return () => {
      cancelAnimationFrame(frame);
    };
  }, []);
  return questionRef;
}

/**
 * Availability, asked in the order people actually decide.
 *
 * It used to be court-major: a card per court, each with its own duration
 * picker and its own copy of every hour. Twelve courts turned forty-five
 * distinct times into hundreds of buttons and drew the duration control a
 * dozen times, and nobody arrives wanting court 7 — they arrive wanting
 * Saturday at 20:00. The hour is the question now; the court is asked
 * afterwards, always, even when only one is free: the player sees which court
 * and what it costs before the confirm page, and that tap is the one that
 * continues, so there is no separate Continue button.
 *
 * The duration sits at the top, once. It filters the entire search — the
 * server generates the grid of valid start times from it — so it never
 * belonged inside a card describing one court.
 */
export function CourtSelector({
  courts,
  date,
  slug,
  selected,
  onSelect,
  onContinue,
  continuePending,
  pendingStartTime,
  onPendingStartTimeChange,
}: CourtSelectorProps) {
  const { handleSlotClick } = useCourtSelectorState({ onSelect });

  const options = useMemo(() => buildTimeOptions(courts), [courts]);
  const hours = useMemo(() => buildRulerHours(courts, date), [courts, date]);
  // `pendingStartTime` already answers itself away once its hour stops being
  // on offer — the page derives it from the same availability this grid is
  // built from (see `ComplexPage`'s `isStartTimeStillOffered`) rather than
  // this component writing it back up. So a `pendingStartTime` this grid does
  // not recognize is simply not found here either, with no effect needed to
  // reconcile the two.
  // An hour restored from the confirm page's "Cambiar horario" link
  // (`?time=`) reopens its court question directly.
  const pendingTime = options.find((o) => o.startTime === pendingStartTime) ?? null;
  const swapped = useHasChanged(pendingTime !== null);
  const swapClass = cn('scroll-mt-6', swapped && 'animate-fade-in-scale');

  const questionRef = useShownWhenRestored(pendingTime !== null);

  function handleSelectTime(option: TimeOption) {
    onPendingStartTimeChange(option.startTime);
  }

  // Choosing a court is the last question, so it continues on its own, the
  // way answering the sport or the duration moves on without a button.
  function handleSelectCourt(entry: CourtAtTime) {
    const selection = handleSlotClick(entry.court, entry.slot);
    if (selection) onContinue(selection);
  }

  if (options.length === 0) {
    return <p className="text-text-tertiary py-8 text-center text-sm">{t.publicBooking.noAvailability}</p>;
  }

  // Either the hours or the courts, never both — see `CourtQuestion`.
  if (pendingTime) {
    return (
      <div key="courts" ref={questionRef} className={swapClass}>
        <CourtQuestion
          option={pendingTime}
          selected={selected}
          pending={continuePending}
          onSelectCourt={handleSelectCourt}
        />
      </div>
    );
  }

  return (
    <div key="hours" ref={questionRef} data-testid="time-options" className={cn(swapClass, 'space-y-6')}>
      <TimeRuler
        hours={hours}
        waitlist={slug && date ? { slug, date } : null}
        initialStartTime={selected?.slot.start_time ?? null}
        severalCourts={courts.length > 1}
        onSelectTime={handleSelectTime}
      />
    </div>
  );
}
