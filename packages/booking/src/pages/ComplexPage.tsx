import { HTTPError } from 'ky';
import { useComplexBySlug } from '../hooks/useComplexBySlug';
import { useAvailability } from '../hooks/useAvailability';
import { useShownDateStr } from './complex-page/useShownDateStr';
import { useComplexPageState } from './complex-page/useComplexPageState';
import { useSlotInvalidation, isStartTimeStillOffered } from './complex-page/useSlotInvalidation';
import { useAvailableSports } from './complex-page/useAvailableSports';
import { useFilteredCourts } from './complex-page/useFilteredCourts';
import { useEmptyDay } from './complex-page/useEmptyDay';
import { useHandleContinue } from './complex-page/useHandleContinue';
import { useHoldChallenge } from './complex-page/useHoldChallenge';
import { useReleaseLeftHold } from './complex-page/useReleaseLeftHold';
import { TurnstileField } from '../components/booking-form/TurnstileField';
import { NotFoundState } from './complex-page/NotFoundState';
import { ComplexErrorState } from './complex-page/ComplexErrorState';
import { SkeletonSlotGrid } from '../components/SkeletonSlotGrid';
import { ComplexPageContent } from './complex-page/ComplexPageContent';
import { waitlistNoticeApplies } from './complex-page/waitlistNotice';

// 404 means the slug never resolved to a complex; anything else (500, a
// dropped connection) is recoverable, so it gets a retry instead of the same
// dead-end "not found" message.
function ComplexLoadError({ slug, error, onRetry }: { slug: string; error: unknown; onRetry: () => void }) {
  const notFound = error instanceof HTTPError && error.response.status === 404;
  if (notFound) {
    return <NotFoundState slug={slug} />;
  }
  return <ComplexErrorState onRetry={onRetry} />;
}

/** Availability, the slots derived from it, and the "which court?" question it answers away when its hour stops being offered. */
function useComplexAvailability(slug: string | undefined, state: ReturnType<typeof useComplexPageState>) {
  const shownDateStr = useShownDateStr(slug ?? '', state.dateStr, state.debouncedDateStr, state.duration);
  const {
    data: availability,
    isLoading: availLoading,
    isPlaceholderData: availPlaceholder,
    isError: availError,
    refetch: refetchAvailability,
  } = useAvailability(slug, shownDateStr, state.duration);

  // Stale from the tap, not from the request: an uncached date waits 300 ms
  // (`useDebouncedDateStr`) before the query key changes, and in that window
  // the previous day's hours would still be on screen as if nothing happened.
  const availStale = availPlaceholder || state.dateStr !== shownDateStr;

  const activeSlot = useSlotInvalidation(state.selectedSlot, availability);
  const filteredCourts = useFilteredCourts(availability, state.sportFilter);
  // The open "which court?" question answers itself away when its hour is no
  // longer on offer — derived here (not written back up from `CourtSelector`,
  // which owns none of this state).
  // The raw hour from the link, not the one still offered: when every court is
  // taken at that hour it is no longer offered, and that is exactly when the
  // visitor needs to hear why.
  const waitlistTakenFirst = waitlistNoticeApplies(
    state.waitlistNotice,
    { date: state.dateStr, time: state.pendingStartTime, duration: state.duration },
    filteredCourts,
  );
  const activePendingStartTime = isStartTimeStillOffered(state.pendingStartTime, filteredCourts)
    ? state.pendingStartTime
    : null;
  // Why an empty grid is empty: a filter, or a day with nothing left to book.
  const emptyDay = useEmptyDay({
    slug: slug ?? '',
    dateStr: shownDateStr,
    duration: state.duration,
    availability,
    shownCourts: filteredCourts,
  });

  return {
    availability,
    availLoading,
    availStale,
    availError,
    onAvailRetry: () => {
      void refetchAvailability();
    },
    activeSlot,
    filteredCourts,
    activePendingStartTime,
    emptyDay,
    waitlistTakenFirst,
  };
}

function ComplexPageLoadGuard({
  slug,
  isLoading,
  error,
  complexData,
  onRetryComplex,
}: {
  slug: string;
  isLoading: boolean;
  error: unknown;
  complexData: unknown;
  onRetryComplex: () => void;
}) {
  // The storefront always seeds the complex, so this is for a host that does not.
  if (isLoading) {
    return <SkeletonSlotGrid />;
  }
  if (error) {
    return <ComplexLoadError slug={slug} error={error} onRetry={onRetryComplex} />;
  }
  if (!complexData) {
    return <NotFoundState slug={slug} />;
  }
  return null;
}

function useComplexContinue(
  slug: string | undefined,
  complexData: ReturnType<typeof useComplexBySlug>['data'],
  activeSlot: ReturnType<typeof useSlotInvalidation>,
  dateStr: string,
) {
  const mpConnected = !!complexData?.complex.payments_enabled;
  const hold = useHoldChallenge();
  const { handleContinue, pending } = useHandleContinue(
    slug,
    complexData?.complex,
    mpConnected,
    activeSlot,
    dateStr,
    hold.challenge,
  );
  return { mpConnected, handleContinue, continuePending: pending, hold };
}

/**
 * Just the content JSX, pulled out of `ComplexPage` to keep that component
 * under the file's line-count lint budget — every hook stays called
 * unconditionally in `ComplexPage`, before the loading guard, so this split
 * changes nothing about when availability starts fetching.
 */
function ComplexPageBody({
  complexData,
  state,
  availableSports,
  availabilityBag,
  continueBag,
}: {
  complexData: NonNullable<ReturnType<typeof useComplexBySlug>['data']>;
  state: ReturnType<typeof useComplexPageState>;
  availableSports: ReturnType<typeof useAvailableSports>;
  availabilityBag: ReturnType<typeof useComplexAvailability>;
  continueBag: ReturnType<typeof useComplexContinue>;
}) {
  const { complex, schedules, courts } = complexData;
  const { mpConnected, handleContinue, continuePending, hold } = continueBag;
  const {
    availability,
    availLoading,
    availStale,
    availError,
    activeSlot,
    filteredCourts,
    activePendingStartTime,
    emptyDay,
  } = availabilityBag;

  return (
    <ComplexPageContent
      complex={complex}
      schedules={schedules}
      courts={courts}
      mpConnected={mpConnected}
      selectedDate={state.selectedDate}
      onDateSelect={state.handleDateSelect}
      availableSports={availableSports}
      sportFilter={state.sportFilter}
      onSportFilterChange={state.handleSportFilter}
      availLoading={availLoading}
      availError={availError}
      onAvailRetry={availabilityBag.onAvailRetry}
      availStale={availStale}
      availability={availability}
      dateStr={state.dateStr}
      filteredCourts={filteredCourts}
      selectedSlot={activeSlot}
      onSelectSlot={state.setSelectedSlot}
      onContinue={handleContinue}
      continuePending={continuePending}
      duration={state.duration}
      selectedDuration={state.selectedDuration}
      onDurationChange={state.handleDurationChange}
      pendingStartTime={activePendingStartTime}
      onPendingStartTimeChange={state.setPendingStartTime}
      answeredFromUrl={state.answeredFromUrl}
      emptyDay={emptyDay}
      waitlistTakenFirst={availabilityBag.waitlistTakenFirst}
      challenge={<TurnstileField key={hold.generation} onTokenChange={hold.onTokenChange} />}
    />
  );
}

export default function ComplexPage({ slug }: { slug: string }) {
  const { data: complexData, isLoading, error, refetch: refetchComplex } = useComplexBySlug(slug);
  useReleaseLeftHold(slug);
  const state = useComplexPageState(complexData?.schedules);
  const availableSports = useAvailableSports(complexData);

  const availabilityBag = useComplexAvailability(slug, state);
  const continueBag = useComplexContinue(
    slug,
    complexData,
    availabilityBag.activeSlot,
    state.dateStr,
  );

  if (isLoading || error || !complexData) {
    return (
      <ComplexPageLoadGuard
        slug={slug}
        isLoading={isLoading}
        error={error}
        complexData={complexData}
        onRetryComplex={() => {
          void refetchComplex();
        }}
      />
    );
  }

  return (
    <ComplexPageBody
      complexData={complexData}
      state={state}
      availableSports={availableSports}
      availabilityBag={availabilityBag}
      continueBag={continueBag}
    />
  );
}
