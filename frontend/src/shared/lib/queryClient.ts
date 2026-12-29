import { QueryCache, QueryClient, MutationCache, CancelledError } from '@tanstack/react-query';
import { HTTPError } from 'ky';
import { captureException } from './observability';
import { ApiResponseError } from './apiParse';
import { EXPECTED_STATUSES, httpErrorTags, isAbortError } from './errorReporting';

/**
 * Shared `onError` for both caches (see `queryClient` below).
 *
 * Everything is reported except what is known not to be a fault: an
 * expected-status `HTTPError` (see `EXPECTED_STATUSES`), an `ApiResponseError`
 * (`parseWith` already reported it, with its context, when it threw) and a
 * cancelled or aborted request. A bug in a queryFn, a `select` or a mutation,
 * or a raw `fetch` that failed, has no status and never came through ky, and
 * is exactly what Sentry is for. An `HTTPError` carries the status, path and
 * `X-Request-ID` tags that match the event to the backend's log line.
 */
function reportQueryError(error: unknown): void {
  if (error instanceof ApiResponseError || error instanceof CancelledError || isAbortError(error)) return;

  if (error instanceof HTTPError) {
    if (EXPECTED_STATUSES.has(error.response.status)) return;
    captureException(error, { tags: httpErrorTags(error) });
    return;
  }

  captureException(error);
}

/**
 * Which query failures stop being the component's problem.
 *
 * A 4xx is part of what a screen is for — an empty result, a permission it has
 * copy for, a form the backend rejected — and it is rendered in place. A 5xx is
 * not: the backend broke, the component has nothing true to draw, and every
 * screen used to invent its own half-answer for it (a blank list, a zeroed
 * stat, a spinner that stopped). Throwing hands those to the `ErrorBoundary`
 * that is already mounted around every route, which says so once and offers a
 * retry. A query that genuinely renders its own 5xx state opts out with an
 * explicit `throwOnError: false`.
 *
 * Only with nothing to draw: a failed refetch over cached data keeps that data
 * on screen (`isRefetchError` is how a view says it may be outdated).
 */
function isServerError(error: unknown): boolean {
  return error instanceof HTTPError && error.response.status >= 500;
}

export const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: reportQueryError }),
  mutationCache: new MutationCache({ onError: reportQueryError }),
  defaultOptions: {
    queries: {
      staleTime: 5 * 60 * 1000,
      gcTime: 10 * 60 * 1000,
      // Off, because the transport already did it. `ky.ts`'s RETRY retries
      // every GET twice on exactly the "not now" failures worth repeating
      // (408/429/5xx, a timeout, a dropped connection), with its own backoff.
      // A retry here multiplied against that one: a public complex page
      // against a 500ing API made six requests over 3.4 s before the visitor
      // was told anything, and the Lighthouse trace for `/:slug` showed the
      // whole of that backoff sitting in front of the largest paint. One
      // policy, in the layer that owns the request — a 5xx that survives it
      // reaches `throwOnError` below, which is what puts a retry button in
      // front of the person instead of a longer spinner.
      retry: false,
      throwOnError: (error, query) => query.state.data === undefined && isServerError(error),
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: 0,
    },
  },
});
