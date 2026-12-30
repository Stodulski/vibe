import { describe, it, expect, vi, beforeEach } from 'vitest';
// @vitest-environment node
import { HTTPError, NetworkError, TimeoutError } from 'ky';
import type { NormalizedOptions } from 'ky';
import { z } from 'zod';
import { ApiError } from './ApiError';
import { ApiResponseError } from './apiParse';

const mockCaptureException = vi.fn<(...args: unknown[]) => void>();

// The facade, not the SDK: `queryClient` reports through
// `./observability`, which queues until `@sentry/react` has finished
// loading (see `observability.ts`). What matters here is what it is handed.
vi.mock('./observability', () => ({
  captureException: (...args: unknown[]) => {
    mockCaptureException(...args);
  },
}));

const { queryClient } = await import('./queryClient');

function makeHttpError(status: number, url = 'https://api.vibe.com.ar/v1/bookings', headers?: HeadersInit) {
  const response = new Response(null, { status, ...(headers ? { headers } : {}) });
  const request = new Request(url);
  return new HTTPError(response, request, {} as NormalizedOptions);
}

describe('queryClient', () => {
  // `ky.ts`'s RETRY already retries every GET twice on 408/429/5xx, a timeout
  // and a dropped connection. A second policy here multiplied against it —
  // six requests and 3.4 s of backoff in front of the public complex page's
  // largest paint — so the transport owns retrying and this owns what to draw
  // when it gives up.
  it('leaves retrying to the transport instead of multiplying against it', () => {
    expect(queryClient.getDefaultOptions().queries?.retry).toBe(false);
  });

  it('throws a 5xx to the error boundary and keeps every 4xx inline', () => {
    const throwOnError = queryClient.getDefaultOptions().queries?.throwOnError;
    if (typeof throwOnError !== 'function') throw new Error('expected a throwOnError predicate');

    for (const status of [500, 502, 503]) {
      expect(throwOnError(makeHttpError(status), { state: {} } as never)).toBe(true);
    }
    for (const status of [400, 401, 403, 404, 422]) {
      expect(throwOnError(makeHttpError(status), { state: {} } as never)).toBe(false);
    }
  });

  // A dropped connection or a schema mismatch has no status. It stays inline:
  // the boundary's copy ("something went wrong, retry") says less than the
  // screen's own offline/empty state does.
  it('does not throw a failure that never got a response at all', () => {
    const throwOnError = queryClient.getDefaultOptions().queries?.throwOnError;
    if (typeof throwOnError !== 'function') throw new Error('expected a throwOnError predicate');

    expect(
      throwOnError(new TimeoutError(new Request('https://api.vibe.com.ar/v1/bookings')), { state: {} } as never),
    ).toBe(false);
    expect(throwOnError(new Error('Invalid API response shape'), { state: {} } as never)).toBe(false);
  });

  it('has retry set to 0 for mutations', () => {
    const defaults = queryClient.getDefaultOptions();
    expect(defaults.mutations?.retry).toBe(0);
  });
});

describe('queryClient error reporting', () => {
  beforeEach(() => {
    mockCaptureException.mockClear();
  });

  it('does not report an expected 401/403/404/422 HTTPError', () => {
    for (const status of [401, 403, 404, 422]) {
      queryClient.getQueryCache().config.onError?.(makeHttpError(status), { state: {} } as never);
    }
    expect(mockCaptureException).not.toHaveBeenCalled();
  });

  it('reports a 500 HTTPError with status, pathname and request_id tags', () => {
    const error = makeHttpError(500, 'https://api.vibe.com.ar/v1/bookings?date=2026-03-18', {
      'X-Request-Id': 'req-123',
    });
    queryClient.getQueryCache().config.onError?.(error, { state: {} } as never);
    expect(mockCaptureException).toHaveBeenCalledWith(error, {
      tags: { status: 500, pathname: '/v1/bookings', request_id: 'req-123' },
    });
  });

  it('reports a 500 HTTPError without a request_id tag when the header is absent', () => {
    const error = makeHttpError(500);
    queryClient.getQueryCache().config.onError?.(error, { state: {} } as never);
    expect(mockCaptureException).toHaveBeenCalledWith(error, {
      tags: { status: 500, pathname: '/v1/bookings' },
    });
  });

  // Every failure from the shared ky client is an `ApiError`, which read
  // `X-Request-ID` once when it was built. The tag has to come from there,
  // not from a second read of the headers, or the two could disagree.
  it('reports an ApiError with the request_id it already carries', () => {
    const error = new ApiError(
      makeHttpError(500, 'https://api.vibe.com.ar/v1/bookings', { 'X-Request-ID': 'req-from-api-error' }),
    );
    queryClient.getQueryCache().config.onError?.(error, { state: {} } as never);
    expect(mockCaptureException).toHaveBeenCalledWith(error, {
      tags: { status: 500, pathname: '/v1/bookings', request_id: 'req-from-api-error' },
    });
  });

  it('still skips an expected status when it arrives as an ApiError', () => {
    queryClient.getQueryCache().config.onError?.(new ApiError(makeHttpError(422)), { state: {} } as never);
    expect(mockCaptureException).not.toHaveBeenCalled();
  });

  it('reports a TimeoutError', () => {
    const error = new TimeoutError(new Request('https://api.vibe.com.ar/v1/bookings'));
    queryClient.getMutationCache().config.onError?.(error, {}, {}, { state: {} } as never, { state: {} } as never);
    expect(mockCaptureException).toHaveBeenCalledWith(error);
  });

  it('reports a NetworkError', () => {
    const error = new NetworkError(new Request('https://api.vibe.com.ar/v1/bookings'));
    queryClient.getMutationCache().config.onError?.(error, {}, {}, { state: {} } as never, { state: {} } as never);
    expect(mockCaptureException).toHaveBeenCalledWith(error);
  });
});

describe('queryClient error reporting: everything else is reported', () => {
  beforeEach(() => {
    mockCaptureException.mockClear();
  });

  // A bug in a queryFn, a `select` or a mutation (a TypeError reading a
  // missing field, a raw `fetch` that failed) is exactly what Sentry is for:
  // it has no status and never came through ky, and it used to be dropped.
  it('reports a plain error thrown by a query or a mutation', () => {
    const queryBug = new TypeError("Cannot read properties of undefined (reading 'id')");
    queryClient.getQueryCache().config.onError?.(queryBug, { state: {} } as never);
    const mutationBug = new Error('Failed to load MercadoPago fees');
    queryClient
      .getMutationCache()
      .config.onError?.(mutationBug, {}, {}, { state: {} } as never, { state: {} } as never);
    expect(mockCaptureException).toHaveBeenCalledWith(queryBug);
    expect(mockCaptureException).toHaveBeenCalledWith(mutationBug);
  });

  // `parseWith` already reported it, with its context, when it threw.
  it('does not report an ApiResponseError a second time', () => {
    const error = new ApiResponseError('test.context', new z.ZodError([]));
    queryClient.getQueryCache().config.onError?.(error, { state: {} } as never);
    expect(mockCaptureException).not.toHaveBeenCalled();
  });

  it('does not report an aborted request', () => {
    queryClient
      .getQueryCache()
      .config.onError?.(new DOMException('The user aborted a request.', 'AbortError'), { state: {} } as never);
    expect(mockCaptureException).not.toHaveBeenCalled();
  });

  // 409 is how this backend answers a business conflict (a slot already
  // taken, a series that overlaps), and 429 a rate limit: both are rendered
  // in place and neither is the app breaking.
  it('does not report a 409 conflict or a 429 rate limit', () => {
    for (const status of [409, 429]) {
      queryClient.getQueryCache().config.onError?.(makeHttpError(status), { state: {} } as never);
      queryClient
        .getMutationCache()
        .config.onError?.(new ApiError(makeHttpError(status)), {}, {}, { state: {} } as never, { state: {} } as never);
    }
    expect(mockCaptureException).not.toHaveBeenCalled();
  });
});
