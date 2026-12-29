import { useEffect, useRef, useCallback, type RefObject } from 'react';
import { useQueryClient, type QueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { queryKeys } from '@/shared/lib/queryKeys';
import { invalidateBookingSideEffects } from '@/shared/lib/bookingInvalidation';
import { bootstrapSession, isRefreshRefused, refreshAccessToken } from '@/shared/lib/ky';
import { env } from '@/shared/lib/env';
import { ES_AR } from '@/shared/i18n/es_AR';

const t = ES_AR;

const MAX_RETRIES = 3;
const RETRY_DELAY = 3_000;
const LOST_TOAST_ID = 'realtime-lost';

/**
 * Why the stream closed, as told by the server's named terminal event
 * (`event: expired` / `event: unauthorized`, see `internal/realtime/stream.go`
 * on the server) — set by that event's listener just before the connection
 * drops and consumed once by the `onerror` handler that follows it.
 * `null` means the connection dropped without one, i.e. an ordinary network
 * failure.
 */
type StreamCloseReason = 'expired' | 'unauthorized' | null;

/** Everything a booking change can leave stale, heard live or missed while the stream was down. */
function refreshBookingData(queryClient: QueryClient, complexId: string) {
  void Promise.all([
    queryClient.invalidateQueries({ queryKey: queryKeys.bookings.byComplex(complexId) }),
    queryClient.invalidateQueries({ queryKey: queryKeys.bookings.detailBase }),
    // Everything else that occupies hours: blocks and fixed bookings, events, tournaments.
    queryClient.invalidateQueries({ queryKey: queryKeys.courts.blockedSlotsBase(complexId) }),
    queryClient.invalidateQueries({ queryKey: queryKeys.events.base(complexId) }),
    queryClient.invalidateQueries({ queryKey: queryKeys.tournaments.base(complexId) }),
    queryClient.invalidateQueries({ queryKey: queryKeys.dashboard.stats(complexId) }),
    queryClient.invalidateQueries({ queryKey: queryKeys.dashboard.occupancy(complexId) }),
    queryClient.invalidateQueries({ queryKey: queryKeys.dashboard.clients(complexId) }),
    invalidateBookingSideEffects(queryClient, complexId, ['cash', 'clients', 'series']),
  ]);
}

/** The mutable state `wireStreamListeners` needs to react to what the stream tells it. */
interface StreamRefs {
  esRef: RefObject<EventSource | null>;
  retriesRef: RefObject<number>;
  retryTimerRef: RefObject<ReturnType<typeof setTimeout> | undefined>;
  connectRef: RefObject<() => void>;
  lastCloseReasonRef: RefObject<StreamCloseReason>;
  unloadingRef: RefObject<boolean>;
  /** Bumped by every deliberate disconnect, so a probe still in flight knows it is obsolete. */
  generationRef: RefObject<number>;
  /** The retries ran out and nothing is trying to reconnect. */
  gaveUpRef: RefObject<boolean>;
}

/** Restarts the retry budget, for a person asking or the network coming back. */
function reconnectNow(retriesRef: RefObject<number>, connectRef: RefObject<() => void>) {
  retriesRef.current = 0;
  connectRef.current();
}

/**
 * Closes the failed connection and schedules a reconnect.
 *
 * An ordinary drop (the proxy cut the stream, the network blinked, the
 * server restarted) says nothing about the session, so it must not spend
 * the refresh token: `bootstrapSession` reads `/auth/me` and rotates only
 * if that answers 401. Refreshing unconditionally here rotated the token on
 * every drop while the access token was still valid; a rotation the page
 * never got to store (a drop right before it closed) then left the next
 * document presenting a spent token, which the server treats as theft
 * after its concurrent-refresh grace and revokes every session on it.
 */
function handleSSEError(es: EventSource, refs: StreamRefs) {
  const { esRef, retriesRef, retryTimerRef, connectRef, unloadingRef, generationRef, gaveUpRef } = refs;
  es.close();
  esRef.current = null;

  const generation = generationRef.current;
  const exhausted = retriesRef.current >= MAX_RETRIES;
  if (!exhausted) retriesRef.current++;

  const next = () => {
    // Hidden, unloading or gone while the probe ran: nobody to reconnect or tell.
    if (generationRef.current !== generation || unloadingRef.current || document.hidden) return;
    if (!exhausted) {
      retryTimerRef.current = setTimeout(() => {
        connectRef.current();
      }, RETRY_DELAY);
      return;
    }
    gaveUpRef.current = true;
    toast.warning(t.dashboard.realtimeLost, {
      id: LOST_TOAST_ID,
      duration: Infinity,
      action: {
        label: t.layout.retry,
        onClick: () => {
          reconnectNow(retriesRef, connectRef);
        },
      },
    });
  };

  bootstrapSession(undefined, { throwUnlessRefused: true })
    .then((session) => {
      // `null` is definitive: the access token is gone and the refresh was
      // refused. Signed out, stop retrying.
      if (!session) return;
      next();
    })
    .catch(() => {
      // The probe itself failed (a 5xx, a network error): that says nothing
      // about the session, and it is the same blip that dropped the stream.
      // Keep retrying within the budget above.
      next();
    });
}

/**
 * Reconnects right away after a server-initiated stream rotation
 * (`event: expired`). This is not a failure — the server closes the stream on
 * a schedule tied to the access token's own lifetime — so it skips the retry
 * budget and backoff delay that `handleSSEError` applies to genuine
 * connection failures.
 */
function handleStreamExpired(es: EventSource, refs: StreamRefs) {
  const { esRef, retriesRef, connectRef, unloadingRef, generationRef } = refs;
  es.close();
  esRef.current = null;
  retriesRef.current = 0;
  const generation = generationRef.current;
  // Hidden or gone while the refresh ran: that stream is nobody's any more.
  const obsolete = () => generationRef.current !== generation || unloadingRef.current || document.hidden;

  refreshAccessToken()
    .then(() => {
      if (!obsolete()) connectRef.current();
    })
    .catch((error: unknown) => {
      // Refused: the session is over, stop. Otherwise it could not be asked,
      // and the ordinary path retries. It spends the refresh token again only
      // if `/auth/me` says the access token is gone.
      if (!obsolete() && !isRefreshRefused(error)) handleSSEError(es, refs);
    });
}

/**
 * Stops for good after the server tells us this caller is no longer
 * authorized (`event: unauthorized`) — reconnecting would just be denied
 * again. Surfaces it once so the dashboard doesn't silently go stale.
 */
function handleStreamUnauthorized(
  es: EventSource,
  esRef: RefObject<EventSource | null>,
  retryTimerRef: RefObject<ReturnType<typeof setTimeout> | undefined>,
) {
  clearTimeout(retryTimerRef.current);
  es.close();
  esRef.current = null;
  toast.error(t.dashboard.realtimeAccessEnded);
}

/**
 * Registers every listener a stream needs: cache invalidation on
 * `booking_changed`, recording why on the two named terminal events, and
 * dispatching on the `onerror` that follows any of them (or an ordinary
 * network failure) to the right handler above.
 */
function wireStreamListeners(
  es: EventSource,
  complexId: string,
  queryClient: QueryClient,
  refs: StreamRefs,
  isReconnect: boolean,
) {
  es.addEventListener('booking_changed', () => {
    refreshBookingData(queryClient, complexId);
  });

  // Named terminal events arrive as ordinary SSE messages before the server
  // closes the connection, which is what actually triggers `onerror` below —
  // so these just record why, for `onerror` to read.
  es.addEventListener('expired', () => {
    refs.lastCloseReasonRef.current = 'expired';
  });
  es.addEventListener('unauthorized', () => {
    refs.lastCloseReasonRef.current = 'unauthorized';
  });

  es.onopen = () => {
    refs.retriesRef.current = 0;
    refs.gaveUpRef.current = false;
    toast.dismiss(LOST_TOAST_ID);
    // Whatever changed while there was no stream was never announced.
    if (isReconnect) refreshBookingData(queryClient, complexId);
  };

  es.onerror = () => {
    // The browser drops the stream when the document unloads, and that
    // arrives here as an ordinary error. Refreshing from a dying document
    // rotates the refresh token on the server while the response is thrown
    // away with the page, so the next document presents a stale token and
    // is signed out.
    if (refs.unloadingRef.current) {
      es.close();
      refs.esRef.current = null;
      return;
    }
    const reason = refs.lastCloseReasonRef.current;
    refs.lastCloseReasonRef.current = null;

    if (reason === 'unauthorized') {
      handleStreamUnauthorized(es, refs.esRef, refs.retryTimerRef);
      return;
    }
    if (reason === 'expired') {
      handleStreamExpired(es, refs);
      return;
    }
    handleSSEError(es, refs);
  };
}

/** Subscribes to the page events the stream reacts to; returns the unsubscribe. */
function watchPage({
  onVisibilityChange,
  onPageHide,
  onPageShow,
  onOnline,
}: {
  onVisibilityChange: () => void;
  onPageHide: () => void;
  onPageShow: () => void;
  onOnline: () => void;
}) {
  document.addEventListener('visibilitychange', onVisibilityChange);
  window.addEventListener('pagehide', onPageHide);
  window.addEventListener('pageshow', onPageShow);
  window.addEventListener('online', onOnline);
  return () => {
    document.removeEventListener('visibilitychange', onVisibilityChange);
    window.removeEventListener('pagehide', onPageHide);
    window.removeEventListener('pageshow', onPageShow);
    window.removeEventListener('online', onOnline);
  };
}

/** Opens and closes the stream as the page is shown, hidden, unloaded or comes back online. */
function useStreamLifecycle({
  complexId,
  connect,
  disconnect,
  retriesRef,
  unloadingRef,
  gaveUpRef,
  connectRef,
}: Pick<StreamRefs, 'retriesRef' | 'unloadingRef' | 'gaveUpRef' | 'connectRef'> & {
  complexId: string | null;
  connect: () => void;
  disconnect: () => void;
}) {
  useEffect(() => {
    if (!complexId) return;

    if (!document.hidden) connect();

    const handleVisibility = () => {
      if (document.hidden) {
        disconnect();
      } else {
        retriesRef.current = 0;
        connect();
      }
    };

    const stopWatching = watchPage({
      onVisibilityChange: handleVisibility,
      // Close the stream ourselves before the browser tears the document down,
      // so its `onerror` never runs a token refresh on the way out (see
      // `wireStreamListeners`).
      onPageHide: () => {
        unloadingRef.current = true;
        disconnect();
      },
      // Restored from the back/forward cache: the same document, alive again.
      onPageShow: () => {
        unloadingRef.current = false;
        if (!document.hidden) connect();
      },
      onOnline: () => {
        if (gaveUpRef.current && !document.hidden) reconnectNow(retriesRef, connectRef);
      },
    });

    return () => {
      disconnect();
      stopWatching();
      gaveUpRef.current = false;
      toast.dismiss(LOST_TOAST_ID);
    };
  }, [complexId, connect, disconnect, retriesRef, unloadingRef, gaveUpRef, connectRef]);
}

/**
 * Connects to the SSE endpoint for the given complex and invalidates
 * React Query caches when booking data changes on the server.
 * Pauses connection when tab is hidden to save resources.
 * Automatically refreshes the access token on auth failure.
 *
 * The server may close the stream with a named terminal event before it
 * drops the connection: `expired` (routine rotation or a re-check that
 * couldn't be completed — reconnecting is correct) and `unauthorized` (the
 * periodic re-authorization denied this caller — reconnecting is not). Both
 * are followed by an ordinary `onerror`, so `lastCloseReasonRef` records
 * which one preceded it for `onerror` to act on.
 */
export function useRealtimeEvents(complexId: string | null) {
  const queryClient = useQueryClient();
  const esRef = useRef<EventSource | null>(null);
  const retriesRef = useRef(0);
  const retryTimerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const lastCloseReasonRef = useRef<StreamCloseReason>(null);
  const unloadingRef = useRef(false);
  const generationRef = useRef(0);
  const gaveUpRef = useRef(false);
  // Complexes that already had a stream: any later one may have missed changes.
  const streamedRef = useRef(new Set<string>());
  // Holds the latest `connect` so the retry timer below can call it without
  // referencing `connect` inside its own closure (self-recursive `useCallback`
  // bodies aren't supported by the React Compiler).
  const connectRef = useRef<() => void>(() => {
    /* set after `connect` is defined below */
  });

  const connect = useCallback(() => {
    if (!complexId || esRef.current) return;

    const url = `${env.VITE_API_URL}/complexes/${complexId}/events`;
    const es = new EventSource(url, { withCredentials: true });
    esRef.current = es;
    lastCloseReasonRef.current = null;
    gaveUpRef.current = false;
    const isReconnect = streamedRef.current.has(complexId);
    streamedRef.current.add(complexId);

    const refs = {
      esRef,
      retriesRef,
      retryTimerRef,
      connectRef,
      lastCloseReasonRef,
      unloadingRef,
      generationRef,
      gaveUpRef,
    };
    wireStreamListeners(es, complexId, queryClient, refs, isReconnect);
  }, [complexId, queryClient]);

  useEffect(() => {
    connectRef.current = connect;
  }, [connect]);

  const disconnect = useCallback(() => {
    generationRef.current++;
    clearTimeout(retryTimerRef.current);
    if (esRef.current) {
      esRef.current.close();
      esRef.current = null;
    }
  }, []);

  useStreamLifecycle({ complexId, connect, disconnect, retriesRef, unloadingRef, gaveUpRef, connectRef });
}
