/**
 * The storefront's browser reporter, wired to its configuration: the DSN from
 * PUBLIC_SENTRY_DSN, the release from the build, and @sentry/browser as a lazy chunk that is
 * fetched on the first error only. On the server every call is a no-op; SSR failures go
 * through ./server.ts.
 */
import { PUBLIC_SENTRY_DSN } from 'astro:env/client';
import { createBrowserReporter } from './browser.ts';

const reporter = createBrowserReporter({
  dsn: PUBLIC_SENTRY_DSN,
  release: __LANDING_RELEASE__ || undefined,
  // The SSR build drops the import, so the server function does not ship the browser SDK.
  loadSdk: () => (import.meta.env.SSR ? Promise.reject(new Error('browser only')) : import('./sentry-sdk.ts')),
});

/** The booking flow's `reportError`: failed queries and mutations, API errors, boundaries. */
export function reportStorefrontError(error: unknown, context?: Record<string, unknown>): void {
  if (typeof window === 'undefined') return;
  reporter.report(error, context);
}

/** Reports unhandled errors and rejections on the page. Safe to call more than once. */
export function startStorefrontReporting(): void {
  if (typeof window === 'undefined') return;
  reporter.start(window);
}
