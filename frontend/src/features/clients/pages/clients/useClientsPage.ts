import { useState, useEffect, useMemo, useCallback } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useSelectedComplex } from '@/features/complex';
import { useClients, useClientActions } from '@/features/clients';
import { useIntersectionObserver } from '@/shared/hooks/useIntersectionObserver';

// The search term lives in the URL (`?q=`) rather than only in local state,
// so a refresh or the back button returns the owner to the search they were
// looking at instead of always resetting to an empty list.
function useClientsList(selectedComplexId: string | null) {
  const [searchParams, setSearchParams] = useSearchParams();
  const searchInput = searchParams.get('q') ?? '';
  const [debouncedSearch, setDebouncedSearch] = useState(searchInput);

  const setSearchInput = useCallback(
    (value: string) => {
      setSearchParams(
        (current) => {
          const next = new URLSearchParams(current);
          if (value) next.set('q', value);
          else next.delete('q');
          return next;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedSearch(searchInput);
    }, 300);
    return () => {
      clearTimeout(timer);
    };
  }, [searchInput]);

  const {
    data,
    isLoading,
    isLoadingError,
    isError,
    refetch,
    hasNextPage,
    fetchNextPage,
    isFetchingNextPage,
    isPlaceholderData,
  } = useClients(selectedComplexId, debouncedSearch.trim());
  // With rows on screen, a failed request (background or next page) only marks them stale.
  const isStale = isError && !isLoadingError;

  const sentinelRef = useIntersectionObserver(
    useCallback(() => {
      void fetchNextPage();
    }, [fetchNextPage]),
    // A failed page is retried by the person, not by the sentinel still being in view.
    hasNextPage && !isFetchingNextPage && !isError,
  );

  const clients = useMemo(() => data?.pages.flatMap((p) => p.clients) ?? [], [data]);

  // The rows on screen answer an older search while either is true.
  const isSearching = searchInput.trim() !== debouncedSearch.trim() || isPlaceholderData;

  return {
    isSearching,
    searchInput,
    setSearchInput,
    clients,
    isLoading,
    isError: isLoadingError,
    isStale,
    refetch,
    hasNextPage,
    isFetchingNextPage,
    sentinelRef,
  };
}

export function useClientsPage() {
  const { selectedComplexId } = useSelectedComplex();
  const list = useClientsList(selectedComplexId);
  const actions = useClientActions(selectedComplexId);

  return { selectedComplexId, ...list, ...actions };
}
