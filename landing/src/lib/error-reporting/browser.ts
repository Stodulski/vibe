/**
 * Browser error reporting for the storefront's booking islands.
 *
 * The storefront is a public, search-facing page, so a healthy visit downloads no crash
 * reporter at all: @sentry/browser is fetched on the first error only. Until it arrives,
 * errors are queued, and this module's own window listeners stand in for the SDK's global
 * handlers. When the SDK is ready the listeners are removed in the same tick its handlers
 * take over, so one error is never two reports.
 *
 * The SDK and the window are arguments, so the module runs under node:test.
 */
import { scrubBreadcrumb, scrubEvent } from './scrub.ts';

/** The two SDK calls this module makes. `@sentry/browser` satisfies it. */
export interface BrowserSdk {
  init(options: Record<string, unknown>): unknown;
  captureException(error: unknown, context?: { extra?: Record<string, unknown> }): string;
}

/** The window, or a stand-in under node:test. */
export interface EventTargetLike {
  addEventListener(type: string, listener: (event: Event) => void): void;
  removeEventListener(type: string, listener: (event: Event) => void): void;
}

export interface BrowserReporterOptions {
  /** PUBLIC_SENTRY_DSN. Unset: every call is a no-op and the SDK is never fetched. */
  dsn: string | undefined;
  /** The commit the bundle was built from (VERCEL_GIT_COMMIT_SHA). */
  release: string | undefined;
  loadSdk: () => Promise<BrowserSdk>;
}

export interface BrowserReporter {
  report(error: unknown, context?: Record<string, unknown>): void;
  /** Listens for unhandled errors and rejections on the page. Safe to call more than once. */
  start(target: EventTargetLike): void;
}

/**
 * A tab reporting more than this before the SDK lands is in a render loop; the first ones
 * say what went wrong, the rest are the same error again.
 */
const QUEUE_LIMIT = 50;

/** Same-origin envelope tunnel: landing/vercel.json rewrites it to the Sentry intake. */
export const SENTRY_TUNNEL = '/_r/e';

export function createBrowserReporter({ dsn, release, loadSdk }: BrowserReporterOptions): BrowserReporter {
  let sdk: BrowserSdk | null = null;
  let loading = false;
  let target: EventTargetLike | null = null;
  const queued: [unknown, Record<string, unknown> | undefined][] = [];

  function capture(s: BrowserSdk, error: unknown, context: Record<string, unknown> | undefined) {
    s.captureException(error, context ? { extra: context } : undefined);
  }

  const onError = (raw: Event) => {
    const event = raw as ErrorEvent;
    // A cross-origin script's error arrives as "Script error." with no error object and
    // nothing to act on (browser extensions, third-party tags).
    if (!event.error && event.message === 'Script error.') return;
    report(event.error ?? new Error(event.message));
  };
  const onRejection = (event: Event) => {
    report((event as PromiseRejectionEvent).reason);
  };

  function detach() {
    target?.removeEventListener('error', onError);
    target?.removeEventListener('unhandledrejection', onRejection);
  }

  function load() {
    if (loading) return;
    loading = true;
    loadSdk().then(
      (loaded) => {
        loaded.init({
          dsn,
          tunnel: SENTRY_TUNNEL,
          environment: 'production',
          release,
          sendDefaultPii: false,
          initialScope: { tags: { app: 'landing', side: 'client' } },
          // The SDK starts on the first error, so a session it opened would count only
          // visits that already failed: release-health numbers from it would be wrong.
          integrations: (defaults: { name: string }[]) => defaults.filter((i) => i.name !== 'BrowserSession'),
          beforeSend: scrubEvent,
          beforeBreadcrumb: scrubBreadcrumb,
        });
        detach();
        sdk = loaded;
        for (const [error, context] of queued.splice(0)) capture(loaded, error, context);
      },
      () => {
        // The chunk did not download (offline, blocked). Reporting is best effort; the page
        // must not fail because its crash reporter did.
        queued.length = 0;
      },
    );
  }

  function report(error: unknown, context?: Record<string, unknown>) {
    if (!dsn) return;
    if (sdk) {
      capture(sdk, error, context);
      return;
    }
    if (queued.length < QUEUE_LIMIT) queued.push([error, context]);
    load();
  }

  function start(next: EventTargetLike) {
    if (!dsn || target || sdk) return;
    target = next;
    target.addEventListener('error', onError);
    target.addEventListener('unhandledrejection', onRejection);
  }

  return { report, start };
}
