import * as Sentry from '@sentry/react';
import { createRoutesFromChildren, matchRoutes, useLocation, useNavigationType } from 'react-router-dom';
import { env } from './env';

const REDACTED_EMAIL = '[redacted-email]';
const REDACTED_PHONE = '[redacted-phone]';
const REDACTED_VALUE = '[redacted]';

const EMAIL_PATTERN = /[\w.+-]+@[\w-]+\.[a-zA-Z]{2,}/g;
// A run of 10-15 digits, optionally led by `+` and with spaces/dashes as
// internal separators — long enough to stay clear of 8-digit dates or short
// ids while covering both the app's E.164 numbers (+549...) and the raw
// local format the register form collects (see phoneField in validations.ts).
const PHONE_PATTERN = /\+?\d[\d\s-]{8,14}\d/g;

// Query/body param names that carry a session or verification secret rather
// than data about the request itself — a password-reset or email-verify
// link, a CSRF header echoed into an error, an OAuth callback.
const SENSITIVE_PARAMS = ['token', 'code', 'csrf', 'csrf_token', 'access_token', 'refresh_token'];

function scrubText(value: string): string {
  return value.replace(EMAIL_PATTERN, REDACTED_EMAIL).replace(PHONE_PATTERN, REDACTED_PHONE);
}

function isSensitiveParam(key: string): boolean {
  const lower = key.toLowerCase();
  // R2 presigned PUT URLs (`uploadApi.uploadToR2` in
  // src/features/complex/api/upload.api.ts) carry the AWS SigV4 query
  // params — `X-Amz-Signature` chief among them — that are the actual
  // upload credential. They were reaching Sentry breadcrumbs/events intact
  // through the raw `fetch()` call there, since it bypasses the shared `ky`
  // client entirely and its URL is still logged as request/breadcrumb data.
  return SENSITIVE_PARAMS.includes(lower) || lower.startsWith('x-amz-');
}

/**
 * `URLSearchParams` decodes a value while iterating its entries and
 * re-encodes it on `toString()`/`set()` — scrubbing has to happen on that
 * decoded value, in between, or an email like `juan@example.com` (encoded
 * as `juan%40example.com` in the raw query string) never matches
 * {@link EMAIL_PATTERN}'s literal `@`.
 */
function scrubQueryString(query: string): string {
  const params = new URLSearchParams(query);
  for (const [key, value] of [...params.entries()]) {
    params.set(key, isSensitiveParam(key) ? REDACTED_VALUE : scrubText(value));
  }
  return params.toString();
}

function scrubUrl(url: string): string {
  try {
    const parsed = new URL(url);
    parsed.search = scrubQueryString(parsed.search.replace(/^\?/, ''));
    // A further pass over the whole URL, for PII outside the query string
    // (e.g. an email in the path) — harmless for the query string itself,
    // since a redacted value contains no `@` or long digit run to rematch.
    return scrubText(parsed.toString());
  } catch {
    // Not a parseable absolute URL (a relative path, an already-malformed
    // string) — still worth scrubbing as plain text.
    return scrubText(url);
  }
}

/**
 * `beforeSend`: strips emails, phone numbers and session/verification
 * secrets from an event before it leaves the browser.
 *
 * `DATA_COLLECTION` (below) only stops the SDK from attaching things
 * like cookies or the client IP on its own — it says nothing about values
 * the app itself puts into a URL, an error message or a breadcrumb: a
 * `?token=...` reset link, an email echoed back in a validation error, a
 * phone number in a booking error. Exported for direct unit testing.
 */
export function scrubEvent(event: Sentry.ErrorEvent): Sentry.ErrorEvent {
  const { request } = event;
  if (request?.url) {
    request.url = scrubUrl(request.url);
  }
  if (request && typeof request.query_string === 'string') {
    request.query_string = scrubQueryString(request.query_string);
  }
  for (const value of event.exception?.values ?? []) {
    if (value.value) value.value = scrubText(value.value);
  }
  return event;
}

/** `beforeBreadcrumb`: the same scrub, for the trail leading up to an event. Exported for direct unit testing. */
export function scrubBreadcrumb(breadcrumb: Sentry.Breadcrumb): Sentry.Breadcrumb {
  const url: unknown = breadcrumb.data?.url;
  if (typeof url === 'string' && breadcrumb.data) {
    breadcrumb.data.url = scrubUrl(url);
  }
  if (breadcrumb.message) breadcrumb.message = scrubText(breadcrumb.message);
  return breadcrumb;
}

const URL_WITH_QUERY = /^(?:https?:\/\/|\/)[^\s?]*\?/;

/** Scrubs the query of every URL found anywhere inside `value`; any other string stays as it is. */
function scrubUrlsWithin(value: unknown): unknown {
  if (typeof value === 'string') {
    const base = URL_WITH_QUERY.exec(value)?.[0];
    return base ? base + scrubQueryString(value.slice(base.length)) : value;
  }
  if (Array.isArray(value)) return value.map(scrubUrlsWithin);
  if (value !== null && typeof value === 'object') {
    return Object.fromEntries(Object.entries(value).map(([key, inner]) => [key, scrubUrlsWithin(inner)]));
  }
  return value;
}

/** Event processor: a replay lists the pages it visited, and `beforeSend` never sees a replay. */
export function scrubReplayUrls(event: Sentry.Event): Sentry.Event {
  if ('urls' in event) event.urls = scrubUrlsWithin(event.urls);
  return event;
}

function addressCarriesSecret(): boolean {
  if (typeof window === 'undefined') return false;
  return [...new URLSearchParams(window.location.search).keys()].some(isSensitiveParam);
}

/**
 * Starts Session Replay, but not while the address bar holds a secret (a
 * password-reset link, an email-verify link, Google's callback). A recording
 * opens with the raw page address and the SDK offers no hook to edit it, so on
 * those pages it looks again every second until the secret is gone. Sentry's
 * own navigation hook is no substitute: it skips `replace` navigations.
 */
function startReplay(): void {
  if (addressCarriesSecret()) {
    setTimeout(startReplay, 1000);
    return;
  }
  Sentry.addIntegration(
    Sentry.replayIntegration({ beforeAddRecordingEvent: (event) => scrubUrlsWithin(event) as typeof event }),
  );
}

// Key names never collected: the parts of a header, cookie or query name that
// carry a client IP or a user name.
const IDENTIFYING_KEYS = ['forwarded', '-ip', 'remote-', 'via', '-user'];

/**
 * What the SDK may attach on its own: no user, no client IP, no cookies, no
 * request or response bodies. A category left out is collected by default, so
 * `ExhaustiveDataCollection` makes the build fail when an SDK update adds one.
 */
const DATA_COLLECTION = {
  userInfo: false,
  cookies: false,
  httpHeaders: { request: { deny: IDENTIFYING_KEYS }, response: { deny: IDENTIFYING_KEYS } },
  httpBodies: [],
  // `beforeSend` scrubs errors only; this also covers the URLs of traces.
  urlQueryParams: { deny: [...IDENTIFYING_KEYS, ...SENSITIVE_PARAMS, 'x-amz-', 'email', 'phone'] },
  graphQL: { document: false, variables: false },
  genAI: { inputs: false, outputs: false },
  mcp: { inputs: false, outputs: false },
  databaseQueryData: false,
  queues: false,
  stackFrameVariables: false,
  frameContextLines: 7,
} satisfies Sentry.ExhaustiveDataCollection;

export function initSentry() {
  const dsn = env.VITE_SENTRY_DSN;
  if (!dsn) return;

  Sentry.init({
    dsn,
    // Routes every envelope through this app's own origin instead of
    // straight to ingest.us.sentry.io: ad blockers strip requests to the
    // Sentry host by name, so without a tunnel every error from a visitor
    // running one never reaches Sentry. `vercel.json` rewrites `/_r/e` to
    // the real envelope endpoint.
    tunnel: '/_r/e',
    // `MODE` is Vite's own built-in env var, not a custom `VITE_*` one, so it
    // stays outside the `env` module and its no-bare-`import.meta.env` rule.
    environment: import.meta.env.MODE,
    // The exact commit this bundle was built from (see vite.config.ts's
    // `define`), so an event in Sentry can be traced back to a deploy.
    release: APP_RELEASE,
    dataCollection: DATA_COLLECTION,
    beforeSend: scrubEvent,
    beforeBreadcrumb: scrubBreadcrumb,
    integrations: [
      // Router-aware tracing: transactions are named after the route
      // pattern ("/bookings/:id"-style), not the raw pathname, and render
      // errors get tagged with which route they happened on. The
      // version-suffixed `reactRouterV7BrowserTracingIntegration` is
      // deprecated in favor of this version-agnostic one — same options,
      // "works with React Router v6+" per its own docs.
      Sentry.reactRouterBrowserTracingIntegration({
        useLocation,
        useNavigationType,
        createRoutesFromChildren,
        matchRoutes,
      }),
    ],
    tracesSampleRate: 0.1,
    // Replay is off for ordinary sessions and captures only the minute
    // before a reported error, so it costs nothing until something breaks.
    replaysSessionSampleRate: 0,
    replaysOnErrorSampleRate: 1.0,
  });

  Sentry.addEventProcessor(scrubReplayUrls);
  startReplay();

  // Tag every later event with the PWA/service-worker state at boot, so a
  // report says whether it came from an installed standalone app and which
  // build's worker was controlling the tab.
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    Sentry.setTag('pwa_standalone', String(window.matchMedia('(display-mode: standalone)').matches));
  }
  if (typeof navigator !== 'undefined') {
    // lib.dom types `Navigator.serviceWorker` as always present, but it's
    // absent on a browser too old to support service workers at all and on
    // the test DOM this file's own tests run against (happy-dom) — worth
    // guarding despite the type.
    // eslint-disable-next-line @typescript-eslint/no-unnecessary-condition
    Sentry.setTag('sw_version', navigator.serviceWorker?.controller ? APP_RELEASE : 'none');
  }
}
