import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

const sentryMocks = vi.hoisted(() => ({
  init: vi.fn(),
  captureException: vi.fn(),
  setUser: vi.fn(),
  setTag: vi.fn(),
}));

vi.mock('@sentry/react', () => sentryMocks);
const sentryModule = {
  initSentry: () => {
    sentryMocks.init();
  },
};
vi.mock('./sentry', () => sentryModule);

/**
 * Makes the next `failures` imports of the SDK chunk fail, as a deploy that
 * removed the hashed chunk or a dropped connection makes them fail.
 */
function failChunkImports(failures: number) {
  let left = failures;
  vi.doMock('./sentry', () => {
    if (left > 0) {
      left -= 1;
      throw new Error('Failed to fetch dynamically imported module');
    }
    return sentryModule;
  });
}

const dsn = vi.hoisted(() => ({ value: 'https://key@example.ingest.sentry.io/1' }));
vi.mock('./env', () => ({
  get env() {
    return { VITE_SENTRY_DSN: dsn.value };
  },
}));

/**
 * A fresh copy of the module per test: the queue and the "has the SDK
 * arrived" flag are module state, and a test that starts with the SDK
 * already attached is not testing the window this exists to cover.
 */
async function loadObservability() {
  vi.resetModules();
  return import('./observability');
}

/** Waits for the dynamic imports inside `startObservability` to settle. */
async function settle() {
  await vi.waitFor(() => {
    expect(sentryMocks.init).toHaveBeenCalled();
  });
}

beforeEach(() => {
  dsn.value = 'https://key@example.ingest.sentry.io/1';
  vi.doMock('./sentry', () => sentryModule);
  // `whenIdle` prefers requestIdleCallback; running it inline keeps the test
  // about the queue rather than about the scheduler.
  vi.stubGlobal('requestIdleCallback', (cb: () => void) => {
    cb();
    return 1;
  });
  for (const mock of Object.values(sentryMocks)) mock.mockClear();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('observability', () => {
  it('holds calls made before the SDK arrives and replays them in order', async () => {
    const { captureException, setUser, startObservability } = await loadObservability();

    const first = new Error('before init');
    captureException(first, { tags: { route: '/login' } });
    setUser({ id: 'u1' });
    // Nothing can have reached the SDK yet — it has not been imported.
    expect(sentryMocks.captureException).not.toHaveBeenCalled();

    startObservability();
    await settle();

    expect(sentryMocks.init).toHaveBeenCalledOnce();
    expect(sentryMocks.captureException).toHaveBeenCalledWith(first, { tags: { route: '/login' } });
    expect(sentryMocks.setUser).toHaveBeenCalledWith({ id: 'u1' });
  });

  it('passes a later call straight through once the SDK is attached', async () => {
    const { captureException, startObservability } = await loadObservability();
    startObservability();
    await settle();
    sentryMocks.captureException.mockClear();

    const error = new Error('after init');
    captureException(error);
    expect(sentryMocks.captureException).toHaveBeenCalledWith(error, undefined);
  });

  // The reason `main.tsx` could stop initializing Sentry synchronously: an
  // error thrown while the SDK is still downloading is reported anyway, once
  // it arrives.
  it('reports an unhandled error thrown before the SDK has loaded', async () => {
    let releaseIdle = () => {
      /* replaced below */
    };
    vi.stubGlobal('requestIdleCallback', (cb: () => void) => {
      releaseIdle = cb;
      return 1;
    });

    const { startObservability } = await loadObservability();
    startObservability();

    const error = new Error('during first render');
    window.dispatchEvent(new ErrorEvent('error', { error, message: 'during first render' }));
    expect(sentryMocks.captureException).not.toHaveBeenCalled();

    releaseIdle();
    await settle();

    // Not "handled": nothing caught it, and the tag tells these apart from the
    // ones Sentry's own handlers send once they are installed.
    expect(sentryMocks.captureException).toHaveBeenCalledWith(error, {
      mechanism: { type: 'onerror', handled: false },
      captureContext: { tags: { phase: 'preload' } },
    });
  });

  // Once Sentry's own global handlers are live, this module's stand-ins must
  // be gone, or one thrown error becomes two reports.
  it('stops listening for itself once the SDK has taken over', async () => {
    const { startObservability } = await loadObservability();
    startObservability();
    await settle();
    sentryMocks.captureException.mockClear();

    window.dispatchEvent(new ErrorEvent('error', { error: new Error('after init'), message: 'after init' }));
    expect(sentryMocks.captureException).not.toHaveBeenCalled();
  });

  it('never fetches the SDK when no DSN is configured', async () => {
    dsn.value = '';
    const { captureException, startObservability } = await loadObservability();

    startObservability();
    captureException(new Error('nowhere to send this'));
    await Promise.resolve();

    expect(sentryMocks.init).not.toHaveBeenCalled();
    expect(sentryMocks.captureException).not.toHaveBeenCalled();
  });
});

describe('observability: what reaches Sentry while the SDK is loading', () => {
  it('reports an unhandled rejection before the SDK has loaded as unhandled, tagged preload', async () => {
    const { startObservability } = await loadObservability();
    let releaseIdle = () => {
      /* replaced below */
    };
    vi.stubGlobal('requestIdleCallback', (cb: () => void) => {
      releaseIdle = cb;
      return 1;
    });
    startObservability();

    const reason = new Error('rejected during boot');
    const event = new Event('unhandledrejection') as PromiseRejectionEvent;
    Object.defineProperty(event, 'reason', { value: reason });
    window.dispatchEvent(event);

    releaseIdle();
    await settle();

    expect(sentryMocks.captureException).toHaveBeenCalledWith(reason, {
      mechanism: { type: 'onunhandledrejection', handled: false },
      captureContext: { tags: { phase: 'preload' } },
    });
  });

  it('retries the SDK download once and still delivers what was queued', async () => {
    failChunkImports(1);
    const { captureException, startObservability } = await loadObservability();
    const error = new Error('queued while the chunk failed');
    captureException(error);

    startObservability();
    await settle();

    expect(sentryMocks.captureException).toHaveBeenCalledWith(error, undefined);
  });

  it('gives up after the retry fails: says so once and stops queueing', async () => {
    failChunkImports(2);
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => undefined);
    const { captureException, startObservability } = await loadObservability();
    captureException(new Error('lost'));

    startObservability();
    await vi.waitFor(() => {
      expect(consoleError).toHaveBeenCalledTimes(1);
    });
    // Later reports go nowhere instead of piling up behind an SDK that is
    // never coming, and the failure is not announced again.
    captureException(new Error('also lost'));
    window.dispatchEvent(new ErrorEvent('error', { error: new Error('after giving up'), message: 'x' }));
    expect(consoleError).toHaveBeenCalledTimes(1);
    expect(sentryMocks.init).not.toHaveBeenCalled();
    consoleError.mockRestore();
  });
});
