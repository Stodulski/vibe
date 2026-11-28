import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { http, HttpResponse } from 'msw';
import { server } from '@/test/msw/server';
import { useStore } from '@/shared/stores';
import api, { bootstrapSession } from './ky';

// The session is the one read whose failure is swallowed on purpose: a broken
// /auth/me or /auth/refresh answers "signed out" and the person lands on
// /login. That answer must stay, but a 5xx behind it is the backend breaking,
// not the session ending, and nothing else would ever report it.

const captureException = vi.hoisted(() => vi.fn<(...args: unknown[]) => void>());
vi.mock('./observability', () => ({
  captureException,
  setUser: vi.fn(),
}));

const problem = (status: number) =>
  HttpResponse.json({ type: 'about:blank', title: 'Error', status, detail: 'x' }, { status });

function reportedFlows(): unknown[] {
  return captureException.mock.calls.map(([, context]) => (context as { tags?: { flow?: string } }).tags?.flow);
}

beforeEach(() => {
  captureException.mockClear();
});

describe('bootstrapSession — reporting a session that could not be read', () => {
  it('reports a 5xx from /auth/me as an auth_bootstrap failure and still fails the read', async () => {
    server.use(http.get('*/auth/me', () => problem(502)));

    await expect(bootstrapSession(undefined, { mayHaveSession: false })).rejects.toThrow();

    expect(captureException).toHaveBeenCalledTimes(1);
    expect(captureException.mock.calls[0]?.[1]).toMatchObject({
      tags: { flow: 'auth_bootstrap', status: 502 },
    });
  });

  it('reports a 5xx refresh as an auth_refresh failure and still answers signed out', async () => {
    server.use(
      http.get('*/auth/me', () => problem(401)),
      http.post('*/auth/refresh', () => problem(500)),
    );

    await expect(bootstrapSession(undefined, { mayHaveSession: false })).resolves.toBeNull();

    expect(reportedFlows()).toEqual(['auth_refresh']);
    expect(captureException.mock.calls[0]?.[1]).toMatchObject({ tags: { status: 500 } });
  });

  it('does not report a refused refresh: that is the session ending, not a failure', async () => {
    server.use(
      http.get('*/auth/me', () => problem(401)),
      http.post('*/auth/refresh', () => problem(401)),
    );

    await expect(bootstrapSession(undefined, { mayHaveSession: false })).resolves.toBeNull();
    expect(captureException).not.toHaveBeenCalled();
  });

  it('does not report a 403 from /auth/me', async () => {
    server.use(http.get('*/auth/me', () => problem(403)));

    await expect(bootstrapSession(undefined, { mayHaveSession: false })).rejects.toThrow();
    expect(captureException).not.toHaveBeenCalled();
  });

  it('does not report a request that never reached the server (offline)', async () => {
    server.use(http.get('*/auth/me', () => HttpResponse.error()));

    await expect(bootstrapSession(undefined, { mayHaveSession: false })).rejects.toThrow();
    expect(captureException).not.toHaveBeenCalled();
  });
});

describe('api — a refresh that fails behind a 401', () => {
  const originalLocation = window.location;

  beforeEach(() => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    useStore.getState().setCsrfToken('current');
    Object.defineProperty(window, 'location', {
      value: {
        href: `${originalLocation.origin}/bookings`,
        origin: originalLocation.origin,
        pathname: '/bookings',
        search: '',
        hash: '',
      },
      writable: true,
      configurable: true,
    });
  });

  afterEach(() => {
    vi.useRealTimers();
    Object.defineProperty(window, 'location', { value: originalLocation, writable: true, configurable: true });
  });

  it('reports a 5xx refresh once and still signs the person out', async () => {
    server.use(
      http.get('*/complexes', () => problem(401)),
      http.post('*/auth/refresh', () => problem(503)),
    );

    const pending = api.get('complexes').catch((e: unknown) => e);
    await vi.advanceTimersByTimeAsync(1000);
    await pending;

    expect(reportedFlows()).toEqual(['auth_refresh']);
    expect(useStore.getState().csrfToken).toBeNull();
  });
});
