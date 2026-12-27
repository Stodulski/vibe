/**
 * Storefront error reporting: the browser reporter loads Sentry only when an error happens,
 * the server reporter sends one envelope per failure, and neither lets an email or a phone
 * leave the page. Run with `pnpm test:unit`.
 */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createBrowserReporter, type BrowserSdk } from '../src/lib/error-reporting/browser.ts';
import { buildServerEnvelope, envelopeUrl, reportServerError } from '../src/lib/error-reporting/server.ts';
import { scrubText } from '../src/lib/error-reporting/scrub.ts';

const DSN = 'https://publickey@o1.ingest.us.sentry.io/42';

function fakeSdk() {
  const captured: { error: unknown; context: unknown }[] = [];
  let initOptions: Record<string, unknown> | undefined;
  const sdk: BrowserSdk = {
    init(options) {
      initOptions = options as Record<string, unknown>;
    },
    captureException(error, context) {
      captured.push({ error, context });
      return 'id';
    },
  };
  return { sdk, captured, init: () => initOptions };
}

function fakeWindow() {
  const listeners = new Map<string, Set<(event: Event) => void>>();
  return {
    addEventListener(type: string, listener: (event: Event) => void) {
      if (!listeners.has(type)) listeners.set(type, new Set());
      listeners.get(type)!.add(listener);
    },
    removeEventListener(type: string, listener: (event: Event) => void) {
      listeners.get(type)?.delete(listener);
    },
    dispatch(type: string, event: unknown) {
      for (const listener of [...(listeners.get(type) ?? [])]) listener(event as Event);
    },
    count(type: string) {
      return listeners.get(type)?.size ?? 0;
    },
  };
}

const flush = () => new Promise((resolve) => setTimeout(resolve, 0));

test('without a DSN the reporter never loads the SDK and reports nothing', async () => {
  let loads = 0;
  const reporter = createBrowserReporter({ dsn: undefined, release: 'abc', loadSdk: async () => (loads++, fakeSdk().sdk) });
  const win = fakeWindow();
  reporter.start(win);
  reporter.report(new Error('boom'));
  win.dispatch('error', { error: new Error('late') });
  await flush();
  assert.equal(loads, 0);
  assert.equal(win.count('error'), 0);
});

test('an error loads the SDK once, inits it tagged as the landing behind the tunnel, and captures every queued error', async () => {
  const fake = fakeSdk();
  let loads = 0;
  const reporter = createBrowserReporter({ dsn: DSN, release: 'abc123', loadSdk: async () => (loads++, fake.sdk) });
  const first = new Error('first');
  const second = new Error('second');
  reporter.report(first, { boundary: 'booking-root' });
  reporter.report(second);
  await flush();

  assert.equal(loads, 1);
  const options = fake.init()!;
  assert.equal(options.dsn, DSN);
  assert.equal(options.tunnel, '/_r/e');
  assert.equal(options.environment, 'production');
  assert.equal(options.release, 'abc123');
  const collected = options.dataCollection as Record<string, unknown>;
  assert.equal(collected.userInfo, false);
  assert.equal(collected.cookies, false);
  assert.deepEqual(collected.httpBodies, []);
  assert.deepEqual((options.initialScope as { tags: unknown }).tags, { app: 'landing', side: 'client' });
  assert.deepEqual(
    fake.captured.map((c) => c.error),
    [first, second],
  );
  assert.deepEqual(fake.captured[0]!.context, { extra: { boundary: 'booking-root' } });
});

test('unhandled errors and rejections on the page are reported until the SDK installs its own handlers', async () => {
  const fake = fakeSdk();
  const reporter = createBrowserReporter({ dsn: DSN, release: undefined, loadSdk: async () => fake.sdk });
  const win = fakeWindow();
  reporter.start(win);
  reporter.start(win);
  assert.equal(win.count('error'), 1, 'start is idempotent');

  const thrown = new Error('uncaught');
  win.dispatch('error', { error: thrown, message: 'uncaught' });
  win.dispatch('unhandledrejection', { reason: 'rejected' });
  await flush();

  assert.deepEqual(
    fake.captured.map((c) => c.error),
    [thrown, 'rejected'],
  );
  // The SDK's GlobalHandlers integration takes over, so one error never becomes two reports.
  assert.equal(win.count('error'), 0);
  assert.equal(win.count('unhandledrejection'), 0);
});

test('a cross-origin "Script error." carries nothing to act on and is not reported', async () => {
  let loads = 0;
  const reporter = createBrowserReporter({ dsn: DSN, release: undefined, loadSdk: async () => (loads++, fakeSdk().sdk) });
  const win = fakeWindow();
  reporter.start(win);
  win.dispatch('error', { error: null, message: 'Script error.' });
  await flush();
  assert.equal(loads, 0);
});

test('a failed SDK download does not throw into the page', async () => {
  const reporter = createBrowserReporter({
    dsn: DSN,
    release: undefined,
    loadSdk: () => Promise.reject(new Error('chunk failed')),
  });
  reporter.report(new Error('boom'));
  await flush();
});

test('the browser beforeSend scrubs emails and phones from the message and the URL', async () => {
  const fake = fakeSdk();
  const reporter = createBrowserReporter({ dsn: DSN, release: undefined, loadSdk: async () => fake.sdk });
  reporter.report(new Error('x'));
  await flush();
  const beforeSend = fake.init()!.beforeSend as (event: unknown) => unknown;
  const event = beforeSend({
    request: { url: 'https://vibe.com.ar/c/club/book/success?email=juan%40mail.com&token=secret' },
    exception: { values: [{ value: 'booking for juan@mail.com +54 9 11 5555 1234 failed' }] },
  }) as { request: { url: string }; exception: { values: { value: string }[] } };
  assert.doesNotMatch(event.request.url, /juan|secret/);
  assert.doesNotMatch(event.exception.values[0]!.value, /juan@mail\.com|5555/);
});

test('scrubText removes emails and phone numbers but keeps dates and short ids', () => {
  assert.equal(scrubText('juan@mail.com called +5491155551234'), '[redacted-email] called [redacted-phone]');
  assert.equal(scrubText('slot 2026-11-28 court 12'), 'slot 2026-11-28 court 12');
});

test('the envelope URL is the DSN project envelope endpoint', () => {
  assert.equal(envelopeUrl(DSN), 'https://o1.ingest.us.sentry.io/api/42/envelope/?sentry_key=publickey&sentry_version=7');
  assert.equal(envelopeUrl('not a dsn'), null);
});

test('the server envelope is an error event tagged as the landing server, scrubbed, with the request path', () => {
  const error = new Error('lookup for ana@mail.com failed');
  const body = buildServerEnvelope(error, {
    dsn: DSN,
    release: 'abc123',
    tags: { page: 'complex' },
    path: '/c/club-sur',
    eventId: '0123456789abcdef0123456789abcdef',
    now: new Date('2026-11-28T12:00:00Z'),
  });
  const [header, itemHeader, payload] = body.split('\n').map((line) => JSON.parse(line));
  assert.equal(header.event_id, '0123456789abcdef0123456789abcdef');
  assert.equal(header.dsn, DSN);
  assert.equal(itemHeader.type, 'event');
  assert.equal(payload.level, 'error');
  assert.equal(payload.platform, 'node');
  assert.equal(payload.environment, 'production');
  assert.equal(payload.release, 'abc123');
  assert.deepEqual(payload.tags, { app: 'landing', side: 'server', page: 'complex' });
  assert.equal(payload.transaction, '/c/club-sur');
  assert.equal(payload.exception.values[0].type, 'Error');
  assert.equal(payload.exception.values[0].value, 'lookup for [redacted-email] failed');
  assert.ok(payload.exception.values[0].stacktrace.frames.length > 0, 'the stack travels as frames');
});

test('the server envelope carries the cause chain, so a wrapped API failure says what failed underneath', () => {
  const error = new Error('public API unavailable (HTTP 200)', { cause: new TypeError('fetch failed') });
  const body = buildServerEnvelope(error, { dsn: DSN, release: undefined });
  const payload = JSON.parse(body.split('\n')[2]!);
  // Sentry lists the chain innermost first.
  assert.deepEqual(
    payload.exception.values.map((v: { type: string }) => v.type),
    ['TypeError', 'Error'],
  );
});

test('reportServerError posts the envelope to the DSN endpoint and is a no-op without a DSN', async () => {
  const calls: { url: string; init: RequestInit }[] = [];
  const fetchFn = (async (url: string, init: RequestInit) => {
    calls.push({ url, init });
    return new Response(null, { status: 200 });
  }) as typeof fetch;

  await reportServerError(new Error('down'), { dsn: undefined, release: undefined, fetch: fetchFn });
  assert.equal(calls.length, 0);

  await reportServerError(new Error('down'), { dsn: DSN, release: undefined, fetch: fetchFn });
  assert.equal(calls.length, 1);
  assert.equal(calls[0]!.url, envelopeUrl(DSN));
  assert.equal(calls[0]!.init.method, 'POST');
});

test('a failing Sentry intake never throws into the page render', async () => {
  const fetchFn = (async () => {
    throw new Error('network down');
  }) as typeof fetch;
  await reportServerError(new Error('down'), { dsn: DSN, release: undefined, fetch: fetchFn });
});

test('the complex page reports a failed read, but not a missing or deleted complex', async () => {
  const { ApiError } = await import('../src/lib/api.ts');
  const { isReportableComplexFailure } = await import('../src/lib/error-reporting/server.ts');
  assert.equal(isReportableComplexFailure(new ApiError('not_found', 404)), false);
  assert.equal(isReportableComplexFailure(new ApiError('gone', 410, { gone: { name: 'A', city: 'B', citySlug: 'b' } })), false);
  assert.equal(isReportableComplexFailure(new ApiError('unavailable', 502)), true);
  assert.equal(isReportableComplexFailure(new ApiError('unavailable', null)), true);
  assert.equal(isReportableComplexFailure(new TypeError('x is undefined')), true);
});
