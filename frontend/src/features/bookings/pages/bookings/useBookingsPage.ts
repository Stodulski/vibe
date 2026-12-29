import { useMemo } from 'react';
import { useSelectedComplex, useSchedules } from '@/features/complex';
import { useCourts, useBlockedSlots, useFixedBlocks, useEventBlocks, useMatchBlocks } from '@/features/courts';
import { useBookings, useOnlineHolds, useBookingModals, useBookingActions } from '@/features/bookings';
import { useDateNav } from './use-bookings-page/useDateNav';
import { useOpenCreateFromUrl } from './use-bookings-page/useOpenCreateFromUrl';
import type { CourtEventBlock } from '@/shared/types/api.types';

// Takes a resolved `complexId` rather than resolving it itself — the page
// only ever mounts this hook once `useSelectedComplex` has a real id (see
// `BookingsPage`'s guard), so nothing here needs a `?? ''` fallback for a
// "no complex yet" state that can't actually occur at this point.
export function useBookingsPage(complexId: string) {
  const { complex } = useSelectedComplex();
  const courtsQuery = useCourts(complexId);
  const { data: courts = [] } = courtsQuery;
  const { data: schedules = [] } = useSchedules(complexId, complex?.slug);

  const dateNav = useDateNav();
  const { selectedDate } = dateNav;

  const bookingsQuery = useBookings(complexId, selectedDate);
  const { data: bookings = [] } = bookingsQuery;
  // Holds are advisory, poll on their own and share the bookings request: nothing extra to wait for.
  const { data: onlineHolds } = useOnlineHolds(complexId, selectedDate);
  // The four block lists are one response, so this query stands for all of them.
  const blocksQuery = useBlockedSlots(complexId, selectedDate, selectedDate);
  const { data: blockedSlots = [] } = blocksQuery;
  const { data: fixedBlocks = [] } = useFixedBlocks(complexId, selectedDate, selectedDate);
  const { data: openPlayBlocks = [] } = useEventBlocks(complexId, selectedDate, selectedDate);
  const { data: matchBlocks = [] } = useMatchBlocks(complexId, selectedDate, selectedDate);
  // Events and tournament matches are drawn the same way; one stable list keeps the grid's memoised columns.
  const eventBlocks = useMemo<CourtEventBlock[]>(
    () => [...openPlayBlocks, ...matchBlocks],
    [openPlayBlocks, matchBlocks],
  );

  // Everything that can occupy an hour: with any of it missing, taken hours look free.
  const gridQueries = [bookingsQuery, courtsQuery, blocksQuery];
  const isLoading = gridQueries.some((q) => q.isPending);
  const isError = gridQueries.some((q) => q.isLoadingError);
  const isStale = gridQueries.some((q) => q.isRefetchError);
  const refetch = () => Promise.all(gridQueries.filter((q) => q.isError).map((q) => q.refetch()));

  const modals = useBookingModals(selectedDate, complexId);
  useOpenCreateFromUrl(modals.handleOpenCreate);
  const actions = useBookingActions({
    selectedComplexId: complexId,
    selectedDate,
    selectedBooking: modals.selectedBooking,
    setSelectedBooking: modals.setSelectedBooking,
    setDetailOpen: modals.setDetailOpen,
    setCancelOpen: modals.setCancelOpen,
    setPaymentOpen: modals.setPaymentOpen,
    setManualRefundOpen: modals.setManualRefundOpen,
  });

  return {
    // Complex
    complex,
    selectedComplexId: complexId,
    courts,
    schedules,

    // Date
    ...dateNav,

    // Data
    bookings,
    blockedSlots,
    fixedBlocks,
    eventBlocks,
    onlineHolds,
    isLoading,
    isError,
    isStale,
    refetch,

    // Booking selection + modals
    ...modals,

    // Actions
    ...actions,
  };
}
