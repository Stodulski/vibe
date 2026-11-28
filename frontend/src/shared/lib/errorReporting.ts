import { HTTPError, NetworkError, TimeoutError } from 'ky';
import { ApiError } from '@/shared/lib/ApiError';
import { ApiResponseError } from '@/shared/lib/apiParse';
import { captureException } from '@/shared/lib/observability';

/**
 * Which failures reach Sentry, decided in one place so the query caches, the
 * session reads and the flows that run outside TanStack Query agree.
 */

/**
 * Statuses that are part of normal use rather than the app breaking: an
 * anonymous visit (401), a role boundary (403), a stale link (404), a business
 * conflict the screen explains such as a slot already taken (409), a form the
 * backend rejected (422) and a rate limit (429). Reporting them would be
 * noise, not signal.
 */
export const EXPECTED_STATUSES: ReadonlySet<number> = new Set([401, 403, 404, 409, 422, 429]);

/** A request someone cancelled (navigation, unmount): not a failure. */
export function isAbortError(error: unknown): boolean {
  return typeof error === 'object' && error !== null && (error as { name?: unknown }).name === 'AbortError';
}

/** The request never got a response: a timeout or a dropped connection. */
export function isNoResponseError(error: unknown): boolean {
  return error instanceof TimeoutError || error instanceof NetworkError;
}

/**
 * The tags that let a Sentry event be matched to the backend's own log line.
 * Every failure from the shared client is an `ApiError`, which already read
 * `X-Request-ID`; a bare `HTTPError` (the boot calls that bypass that client)
 * reads the header here.
 */
export function httpErrorTags(error: HTTPError): Record<string, string | number> {
  const requestId = error instanceof ApiError ? error.requestId : error.response.headers.get('X-Request-ID');
  return {
    status: error.response.status,
    pathname: new URL(error.request.url).pathname,
    ...(requestId ? { request_id: requestId } : {}),
  };
}

function reportWithTags(error: unknown, tags: Record<string, string | number>): void {
  captureException(error, {
    tags: { ...(error instanceof HTTPError ? httpErrorTags(error) : {}), ...tags },
  });
}

/**
 * A session read (`/auth/me`) or refresh that failed for a reason other than
 * the session being over.
 *
 * Those failures are answered as "signed out" on purpose, so nothing
 * downstream ever sees them: a 502 on `/auth/me` sent every owner to /login
 * with nothing in Sentry. A 401/403 is the session ending and a request that
 * never reached the server is the person's connection; neither is reported.
 * A malformed body was already reported by `parseWith`.
 */
export function reportAuthFailure(error: unknown, flow: 'auth_bootstrap' | 'auth_refresh'): void {
  if (error instanceof HTTPError && (error.response.status === 401 || error.response.status === 403)) return;
  if (error instanceof NetworkError || isAbortError(error) || error instanceof ApiResponseError) return;
  reportWithTags(error, { flow });
}

/**
 * A failure in a flow that runs outside TanStack Query, reported when it is
 * the backend's fault (a 5xx) or the request got no response at all. A 4xx is
 * a refusal the screen already explains.
 */
export function reportServerFailure(error: unknown, flow: string): void {
  const serverError = error instanceof HTTPError && error.response.status >= 500;
  if (!serverError && !isNoResponseError(error)) return;
  reportWithTags(error, { flow });
}
