import ky, { HTTPError, isHTTPError } from 'ky';
import type { Options, RetryOptions } from 'ky';
import { ApiError } from '@/shared/lib/ApiError';
import { queryClient } from '@/shared/lib/queryClient';
import { useStore } from '@/shared/stores';
import { env } from '@/shared/lib/env';
import { parseWith } from '@/shared/lib/apiParse';
import { reportAuthFailure } from '@/shared/lib/errorReporting';
import { currentUserResponseSchema, refreshResponseSchema } from '@/shared/schemas/auth.schema';
import type { CurrentUserResponse, RefreshResponse } from '@/shared/types/api.types';

let refreshPromise: Promise<void> | null = null;

/**
 * How long to wait before the one retry of a failed refresh.
 *
 * Two tabs share the cookie jar. When the access token expires, each tab's
 * first 401 starts its own refresh; the request that leaves second still
 * carries the refresh token the first one is about to spend, and the server
 * refuses it. By the time this delay is over, the sibling's response has put
 * the new cookie in the jar, so the retry sends that one and succeeds — and
 * this tab gets its own access token and CSRF token from it. A refresh token
 * that was really revoked fails the retry too, and only then is the session
 * treated as gone.
 */
export const REFRESH_RETRY_DELAY_MS = 600;

/**
 * A malformed refresh body (e.g. missing `csrf_token`) is validated here and
 * turned into an `ApiResponseError` thrown out of `.json()`'s `.then()`
 * chain, rather than being read as-is — `refreshAccessToken` below has no
 * other check on `data`, so without this an absent `csrf_token` would flow
 * straight into `setCsrfToken(undefined)` and silently leave every later
 * request with no CSRF header. Throwing here instead means a malformed
 * refresh takes the exact same path as a rejected (401) refresh: the retry
 * in `refreshAccessToken`'s `catch`, and — if the retry is malformed too —
 * the caller's own catch in `ky.ts`'s `afterResponse` hook, which logs the
 * user out and redirects to `/login`.
 */
function postRefresh(): Promise<RefreshResponse> {
  return ky
    .post('auth/refresh', {
      prefix: env.VITE_API_URL,
      credentials: 'include',
    })
    .json()
    .then(parseWith(refreshResponseSchema, 'ky.postRefresh'));
}

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => {
    setTimeout(resolve, ms);
  });
}

export interface RefreshOptions {
  /**
   * Retry a refused refresh once, after `REFRESH_RETRY_DELAY_MS` (the sibling-tab
   * race above). A browser that has never signed in has no session for a sibling
   * tab to be renewing, so there is nothing for that retry to wait on.
   */
  retryOnFailure?: boolean;
}

export async function refreshAccessToken({ retryOnFailure = true }: RefreshOptions = {}): Promise<void> {
  if (refreshPromise) return refreshPromise;

  refreshPromise = (async () => {
    let data: RefreshResponse;
    try {
      try {
        data = await postRefresh();
      } catch (error) {
        if (!retryOnFailure) throw error;
        await delay(REFRESH_RETRY_DELAY_MS);
        data = await postRefresh();
      }
    } catch (error) {
      // Every caller answers a failed refresh as "session gone". For a 5xx
      // that answer is wrong and would otherwise reach nothing; reported here,
      // once per refresh however many callers share it.
      reportAuthFailure(error, 'auth_refresh');
      throw error;
    }

    useStore.getState().setCsrfToken(data.csrf_token);
  })();

  try {
    await refreshPromise;
    return;
  } finally {
    refreshPromise = null;
  }
}

/**
 * Whether a failed refresh is the server's answer that the session is over.
 * Anything else (a 5xx, a dropped connection, a timeout) only means it could
 * not be asked.
 */
export function isRefreshRefused(error: unknown): boolean {
  return error instanceof HTTPError && (error.response.status === 401 || error.response.status === 403);
}

/**
 * Reads the current session the way a fresh document load needs it: without
 * spending the refresh token.
 *
 * `GET /auth/me` answers the user together with the CSRF token bound to the
 * access token the cookie carries, so while that access token is alive a
 * page load rotates nothing. Only a 401 (the access token expired) leads to
 * `refreshAccessToken`, after which the read is repeated with the new cookie.
 * That shrinks the window in which a navigation can abort a refresh whose
 * rotation the server already committed, from every page load to at most one
 * per access-token lifetime.
 *
 * Like `postRefresh`, this bypasses the `api` instance and its hooks: the 401
 * hook below logs the visitor out and sends them to `/login`, which is the
 * wrong answer for an anonymous boot on a public or guest page. Here a 401
 * that no refresh can recover is simply "no session", answered as `null`;
 * the store is left to the caller. Any other failure propagates.
 */
export interface BootstrapOptions {
  /**
   * Whether this browser has signed in before (see `sessionHint.ts`). When it
   * has not, a refused refresh is final: there is no session to renew, so the
   * retry would only be answered the same way, later.
   */
  mayHaveSession?: boolean;
  /**
   * Answer `null` only when the refresh was refused (`isRefreshRefused`) and
   * throw when it merely failed, for a caller that would rather try again.
   */
  throwUnlessRefused?: boolean;
}

export async function bootstrapSession(
  signal?: AbortSignal,
  { mayHaveSession = true, throwUnlessRefused = false }: BootstrapOptions = {},
): Promise<CurrentUserResponse | null> {
  try {
    return await getCurrentUser(signal);
  } catch (error) {
    if (!(error instanceof HTTPError) || error.response.status !== 401) {
      // Callers answer this as "signed out" (`useAuth`) or a blip
      // (`useRealtimeEvents`), so nothing downstream reports it.
      reportAuthFailure(error, 'auth_bootstrap');
      throw error;
    }
  }

  try {
    // A refresh that failed for a reason other than the session ending is
    // reported inside `refreshAccessToken`.
    await refreshAccessToken({ retryOnFailure: mayHaveSession });
  } catch (error) {
    if (throwUnlessRefused && !isRefreshRefused(error)) throw error;
    return null;
  }

  try {
    return await getCurrentUser(signal);
  } catch (error) {
    reportAuthFailure(error, 'auth_bootstrap');
    throw error;
  }
}

function getCurrentUser(signal?: AbortSignal): Promise<CurrentUserResponse> {
  return ky
    .get('auth/me', {
      prefix: env.VITE_API_URL,
      credentials: 'include',
      ...withSignal(signal),
    })
    .json()
    .then(parseWith(currentUserResponseSchema, 'ky.getCurrentUser'));
}

/**
 * Methods the backend never checks a CSRF token on (`CSRFProtect`).
 */
const CSRF_FREE_METHODS = new Set(['GET', 'HEAD', 'OPTIONS']);

/**
 * Repeats, once, a write refused because this tab's CSRF token is stale.
 *
 * The CSRF token is derived from the access token, and the access token is
 * renewed every few minutes. The tab that renews it updates its own token;
 * a sibling tab (or the installed app) keeps the cookie the renewal wrote,
 * which is shared, and the CSRF token of the old one, which is not. Its reads
 * keep working, since reads carry no CSRF token, but every write answers 403,
 * and with no 401 to set off a refresh it never recovers until a reload.
 *
 * `GET /auth/me` answers the CSRF token of the access token the cookie
 * carries, without rotating anything. When it is the same as the token the
 * request was sent with, the 403 was a real refusal and is answered
 * unchanged. When it differs, the request is repeated once. That is almost
 * always a CSRF refusal, which the middleware answers before any handler
 * runs; the rare exception (a key rotation, or a sibling refresh landing
 * between the two calls) repeats a refusal that every handler answering 403
 * gives before doing any work, so nothing runs twice either way.
 */
export async function retryOnStaleCsrf({
  request,
  options,
  response,
}: {
  request: Request;
  options: unknown;
  response: Response;
}): Promise<Response> {
  if (response.status !== 403 || CSRF_FREE_METHODS.has(request.method)) {
    return response;
  }

  let current: string;
  try {
    current = (await getCurrentUser()).csrf_token;
  } catch {
    return response;
  }
  if (current === request.headers.get('X-CSRF-Token')) {
    return response;
  }

  useStore.getState().setCsrfToken(current);
  request.headers.set('X-CSRF-Token', current);
  // Same cast as the 401 retry below: `options` is ky's normalized view of
  // the `Options` this request started from. The retry answers its response
  // instead of throwing, so a refusal it meets (a 409 for a taken slot) is
  // turned into an `ApiError` by this client like any other.
  return ky(request, { ...(options as Options), hooks: {}, throwHttpErrors: false });
}

/**
 * Where a session that could not be refreshed has to send the browser.
 *
 * This is a hard navigation — the store is gone and React never gets to
 * render a `<Navigate>` — so the destination cannot ride along in router
 * state the way `ProtectedRoute`'s does. It goes in the query string
 * instead, and `useAuthSuccessHandler` reads it back after the next login
 * and validates it against the same allowlist, so an expired token no
 * longer costs the person the page they were on.
 *
 * Returns `null` when there is nothing to do: already on `/login` or
 * `/register`, where a redirect would only wipe a half-typed form.
 */
export function loginUrlPreserving(location: { pathname: string; search: string }): string | null {
  const { pathname, search } = location;
  if (pathname === '/login' || pathname === '/register') return null;
  return `/login?from=${encodeURIComponent(pathname + search)}`;
}

/**
 * How long a request gets before it is given up on.
 *
 * Ten seconds, not ky's default of ten *thousand* milliseconds' worth of
 * patience on a hung API: past that a spinner is telling the person nothing
 * except that the page is broken, and a `TimeoutError` at least produces a
 * toast and a Sentry event. The one call that legitimately takes longer —
 * the monthly report export, which the backend builds synchronously — passes
 * its own `timeout` per request.
 */
export const REQUEST_TIMEOUT_MS = 10_000;

/**
 * Retry policy, spelled out rather than inherited.
 *
 * ky's defaults happen to be close to this, but they are ky's to change in a
 * major version, and the thing they would silently change is whether a POST
 * that creates a booking can run twice. Only methods that are idempotent by
 * definition are retried, and only on statuses that mean "not now" rather
 * than "no": 4xx other than 408/429 are the caller's fault and repeating them
 * only costs time. POST/PATCH are absent on purpose — the ones that must
 * survive a retry carry an `Idempotency-Key` instead (see the booking hooks).
 */
const RETRY: RetryOptions = {
  limit: 2,
  methods: ['get', 'head', 'options', 'trace'],
  statusCodes: [408, 429, 500, 502, 503, 504],
};

const api = ky.create({
  prefix: env.VITE_API_URL,
  timeout: REQUEST_TIMEOUT_MS,
  retry: RETRY,
  credentials: 'include',
  hooks: {
    beforeError: [
      // Every failure leaving this client is an `ApiError`: the backend's
      // error body read once, here, instead of at each of the twenty-odd
      // call sites that used to re-read `error.data` themselves.
      ({ error }) => (isHTTPError(error) ? new ApiError(error) : error),
    ],
    beforeRequest: [
      ({ request }) => {
        const csrfToken = useStore.getState().csrfToken;
        if (csrfToken) {
          request.headers.set('X-CSRF-Token', csrfToken);
        }
      },
    ],
    afterResponse: [
      retryOnStaleCsrf,
      async ({ request, options, response }) => {
        if (response.status !== 401) {
          return response;
        }

        // Skip token refresh for auth-only endpoints (login, register, etc.)
        // but allow refresh for protected /auth/me endpoints.
        const url = request.url;
        if (url.includes('/auth/') && !url.includes('/auth/me')) {
          return response;
        }

        try {
          await refreshAccessToken();
          // Retry with new cookies (automatically sent) and new CSRF token.
          const csrfToken = useStore.getState().csrfToken;
          if (csrfToken) {
            request.headers.set('X-CSRF-Token', csrfToken);
          }
          return await ky(request, { ...options, hooks: {} });
        } catch {
          useStore.getState().logout();
          // The session's user is cached server state now, not store state, so
          // ending the session has to empty the cache as well. Usually the
          // redirect below reloads the document and takes the cache with it —
          // but `loginUrlPreserving` answers `null` on /login and /register,
          // where nothing reloads and a stale cached user would keep
          // `GuestRoute` bouncing the person away from the form.
          queryClient.clear();
          const target = loginUrlPreserving(window.location);
          if (target) {
            window.location.href = target;
          }
          return response;
        }
      },
    ],
  },
});

export default api;

/**
 * ky forwards `signal` straight to `fetch`'s `RequestInit`, whose DOM typing
 * is `signal?: AbortSignal | null` — no explicit `| undefined`. Every api
 * wrapper in `src/features/*\/api` takes an optional `signal?: AbortSignal`
 * and used to forward it as `{ signal }`; under `exactOptionalPropertyTypes`,
 * an object literal with an explicit `signal: undefined` key doesn't satisfy
 * that DOM type, even though omitting the key entirely does. Spreading this
 * in keeps the key out of the options object when there is no signal.
 */
export function withSignal(signal?: AbortSignal): { signal: AbortSignal } | Record<string, never> {
  return signal ? { signal } : {};
}
