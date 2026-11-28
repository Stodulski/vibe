/**
 * Strips personal data from what the storefront sends to Sentry. The booking flow handles
 * names, emails and phone numbers; none of them may reach an event. Same rules as the app's
 * frontend/src/shared/lib/sentry.ts, kept free of SDK imports so the server reporter and
 * node:test can use it too.
 */

const REDACTED_EMAIL = '[redacted-email]';
const REDACTED_PHONE = '[redacted-phone]';
const REDACTED_VALUE = '[redacted]';

const EMAIL_PATTERN = /[\w.+-]+@[\w-]+\.[a-zA-Z]{2,}/g;
// A run of digits, optionally led by `+`, with spaces or dashes inside. It counts as a phone
// only with 10 or more digits (see scrubText): that covers E.164 numbers and the local format
// the forms collect, and keeps an ISO date (2026-11-28, 8 digits) or a short id readable. The
// app's pattern in frontend/src/shared/lib/sentry.ts counts dashes as digits and redacts dates.
const PHONE_PATTERN = /\+?\d[\d\s-]{8,16}\d/g;
const PHONE_MIN_DIGITS = 10;

// Query parameter names that carry a secret: the checkout's return tokens, a cancel link.
const SENSITIVE_PARAMS = ['token', 'code', 'csrf', 'csrf_token', 'access_token', 'refresh_token'];

export function scrubText(value: string): string {
  return value
    .replace(EMAIL_PATTERN, REDACTED_EMAIL)
    .replace(PHONE_PATTERN, (run) => (run.replace(/\D/g, '').length >= PHONE_MIN_DIGITS ? REDACTED_PHONE : run));
}

function isSensitiveParam(key: string): boolean {
  const lower = key.toLowerCase();
  return SENSITIVE_PARAMS.includes(lower) || lower.startsWith('x-amz-');
}

/** Scrubs decoded values: `juan%40mail.com` only matches the email pattern once decoded. */
function scrubQueryString(query: string): string {
  const params = new URLSearchParams(query);
  for (const [key, value] of [...params.entries()]) {
    params.set(key, isSensitiveParam(key) ? REDACTED_VALUE : scrubText(value));
  }
  return params.toString();
}

export function scrubUrl(url: string): string {
  try {
    const parsed = new URL(url);
    parsed.search = scrubQueryString(parsed.search.replace(/^\?/, ''));
    return scrubText(parsed.toString());
  } catch {
    return scrubText(url);
  }
}

/** The fields of a Sentry event this module touches, so it needs no SDK types. */
export interface ScrubbableEvent {
  request?: { url?: string | undefined; query_string?: unknown } | undefined;
  exception?: { values?: { value?: string | undefined }[] | undefined } | undefined;
  message?: string | undefined;
}

export function scrubEvent<E extends ScrubbableEvent>(event: E): E {
  const { request } = event;
  if (request?.url) request.url = scrubUrl(request.url);
  if (request && typeof request.query_string === 'string') {
    request.query_string = scrubQueryString(request.query_string);
  }
  for (const value of event.exception?.values ?? []) {
    if (value.value) value.value = scrubText(value.value);
  }
  if (event.message) event.message = scrubText(event.message);
  return event;
}

export interface ScrubbableBreadcrumb {
  message?: string | undefined;
  data?: Record<string, unknown> | undefined;
}

export function scrubBreadcrumb<B extends ScrubbableBreadcrumb>(breadcrumb: B): B {
  const url = breadcrumb.data?.url;
  if (typeof url === 'string' && breadcrumb.data) breadcrumb.data.url = scrubUrl(url);
  if (breadcrumb.message) breadcrumb.message = scrubText(breadcrumb.message);
  return breadcrumb;
}
