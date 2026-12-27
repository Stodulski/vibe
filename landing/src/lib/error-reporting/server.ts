/**
 * Server-side error reporting for the storefront's SSR pages.
 *
 * The function sends one Sentry envelope per failure with a plain fetch instead of
 * @sentry/node: the SSR bundle stays free of the SDK and its instrumentation, and a page
 * render needs nothing beyond "this failed, here is the stack". Events are tagged
 * app=landing, side=server and scrubbed like the browser's.
 *
 * fetch is an argument, so the module runs under node:test.
 */
import { ApiError } from '../api.ts';
import { scrubText } from './scrub.ts';

interface StackFrame {
  function?: string;
  filename?: string;
  lineno?: number;
  colno?: number;
  in_app?: boolean;
}

interface ExceptionValue {
  type: string;
  value: string;
  stacktrace?: { frames: StackFrame[] };
}

/** The DSN's envelope endpoint, authenticated by its public key, or null for a malformed DSN. */
export function envelopeUrl(dsn: string): string | null {
  let url: URL;
  try {
    url = new URL(dsn);
  } catch {
    return null;
  }
  const projectId = url.pathname.replace(/^\/+|\/+$/g, '');
  if (!url.username || !projectId) return null;
  return `${url.protocol}//${url.host}/api/${projectId}/envelope/?sentry_key=${url.username}&sentry_version=7`;
}

const V8_FRAME = /^\s*at (?:(.+?) \()?(.+?):(\d+):(\d+)\)?$/;

/** V8 stack lines as Sentry frames, oldest call first as Sentry expects. */
function framesOf(stack: string | undefined): StackFrame[] {
  if (!stack) return [];
  const frames: StackFrame[] = [];
  for (const line of stack.split('\n').slice(1)) {
    const match = V8_FRAME.exec(line);
    if (!match) continue;
    const [, fn, filename, lineno, colno] = match;
    frames.push({
      ...(fn ? { function: fn } : {}),
      filename: filename!,
      lineno: Number(lineno),
      colno: Number(colno),
      in_app: !filename!.includes('node_modules') && !filename!.startsWith('node:'),
    });
  }
  return frames.reverse();
}

function exceptionOf(error: unknown): ExceptionValue {
  if (error instanceof Error) {
    const frames = framesOf(error.stack);
    return {
      type: error.name || 'Error',
      value: scrubText(error.message),
      ...(frames.length > 0 ? { stacktrace: { frames } } : {}),
    };
  }
  return { type: 'Error', value: scrubText(String(error)) };
}

/** The error and its causes, innermost first: Sentry shows the last value as the main one. */
function exceptionChain(error: unknown): ExceptionValue[] {
  const chain: ExceptionValue[] = [];
  const seen = new Set<unknown>();
  let current: unknown = error;
  while (current !== undefined && current !== null && !seen.has(current) && chain.length < 5) {
    seen.add(current);
    chain.unshift(exceptionOf(current));
    current = current instanceof Error ? current.cause : undefined;
  }
  return chain;
}

export interface ServerEnvelopeOptions {
  dsn: string;
  release: string | undefined;
  /** Extra tags, e.g. which page failed. app and side are always set. */
  tags?: Record<string, string>;
  /** The request path, without its query string (it can carry checkout tokens). */
  path?: string;
  eventId?: string;
  now?: Date;
}

export function buildServerEnvelope(error: unknown, options: ServerEnvelopeOptions): string {
  const eventId = options.eventId ?? crypto.randomUUID().replace(/-/g, '');
  const now = options.now ?? new Date();
  const event = {
    event_id: eventId,
    timestamp: now.getTime() / 1000,
    platform: 'node',
    level: 'error',
    environment: 'production',
    ...(options.release ? { release: options.release } : {}),
    ...(options.path ? { transaction: scrubText(options.path) } : {}),
    tags: { ...options.tags, app: 'landing', side: 'server' },
    exception: { values: exceptionChain(error) },
  };
  return [
    JSON.stringify({ event_id: eventId, sent_at: now.toISOString(), dsn: options.dsn }),
    JSON.stringify({ type: 'event' }),
    JSON.stringify(event),
  ].join('\n');
}

export interface ReportServerErrorOptions extends Omit<ServerEnvelopeOptions, 'dsn'> {
  /** PUBLIC_SENTRY_DSN. Unset: a no-op. */
  dsn: string | undefined;
  fetch?: typeof fetch;
  timeoutMs?: number;
}

/**
 * Sends the error to Sentry. Never throws and never rejects: a page that is already
 * answering 503 must not fail a second time because Sentry is unreachable.
 */
export async function reportServerError(error: unknown, options: ReportServerErrorOptions): Promise<void> {
  const { dsn, fetch: fetchFn = fetch, timeoutMs = 2000, ...rest } = options;
  if (!dsn) return;
  const url = envelopeUrl(dsn);
  if (!url) return;
  try {
    await fetchFn(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-sentry-envelope' },
      body: buildServerEnvelope(error, { ...rest, dsn }),
      signal: AbortSignal.timeout(timeoutMs),
    });
  } catch {
    // Best effort; the page already logged the error to the function's own logs.
  }
}

/**
 * Whether a failed read of the complex page is worth a report. A missing complex (404) and a
 * deleted one (410 with a name) are answers, not failures; everything else is.
 */
export function isReportableComplexFailure(error: unknown): boolean {
  if (!(error instanceof ApiError)) return true;
  if (error.kind === 'not_found') return false;
  if (error.kind === 'gone' && error.gone) return false;
  return true;
}
