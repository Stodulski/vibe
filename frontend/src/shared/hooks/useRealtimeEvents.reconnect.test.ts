import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import { toast } from 'sonner';
import { HTTPError } from 'ky';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createElement, type ReactNode } from 'react';
import { http, HttpResponse } from 'msw';
import * as ky from '@/shared/lib/ky';
import { server } from '@/test/msw/server';
import { makeUser } from '@/test/factories';
import { queryKeys } from '@/shared/lib/queryKeys';
import { useRealtimeEvents } from './useRealtimeEvents';

vi.mock('sonner', () => ({ toast: { error: vi.fn(), warning: vi.fn(), dismiss: vi.fn() } }));

class FakeEventSource {
  static instances: FakeEventSource[] = [];
  onopen: (() => void) | null = null;
  onerror: (() => void) | null = null;
  listeners: Record<string, (() => void)[]> = {};
  constructor() {
    FakeEventSource.instances.push(this);
  }
  addEventListener(type: string, listener: () => void) {
    (this.listeners[type] ??= []).push(listener);
  }
  emit(type: string) {
    this.listeners[type]?.forEach((fn) => {
      fn();
    });
  }
  close() {
    /* nothing to release */
  }
}

function latest(): FakeEventSource {
  const es = FakeEventSource.instances.at(-1);
  if (!es) throw new Error('no stream was opened');
  return es;
}

let probe: ReturnType<typeof spyOnProbe>;
function spyOnProbe() {
  return vi.spyOn(ky, 'bootstrapSession');
}
const alive = { user: makeUser(), pending_email: null, csrf_token: 'csrf' } as unknown as Awaited<
  ReturnType<typeof ky.bootstrapSession>
>;

function setHidden(hidden: boolean) {
  Object.defineProperty(document, 'hidden', { value: hidden, configurable: true });
  document.dispatchEvent(new Event('visibilitychange'));
}

function mount() {
  const queryClient = new QueryClient();
  const keys: (readonly unknown[])[] = [
    queryKeys.bookings.byDate('complex-1', '2026-03-18'),
    queryKeys.bookings.detail('b1'),
    queryKeys.dashboard.stats('complex-1'),
  ];
  // What occupies hours: blocks, fixed bookings, events and tournament matches.
  keys.push(
    queryKeys.courts.blockedSlots('complex-1', '2026-03-18', '2026-03-18'),
    queryKeys.events.list('complex-1', '2026-03-18', '2026-04-18'),
    queryKeys.tournaments.list('complex-1', '2026-03-18', '2026-04-18'),
  );
  const seed = () => {
    for (const key of keys) queryClient.setQueryData(key, { seeded: true });
  };
  seed();
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(QueryClientProvider, { client: queryClient }, children);
  const view = renderHook(
    () => {
      useRealtimeEvents('complex-1');
    },
    { wrapper },
  );
  const stale = () => keys.map((key) => queryClient.getQueryState(key)?.isInvalidated);
  return { ...view, seed, stale };
}

/** Drops the newest stream `times` times in a row, letting each retry delay elapse. */
async function drop(times: number) {
  for (let i = 0; i < times; i++) {
    await act(async () => {
      latest().onerror?.();
      await vi.advanceTimersByTimeAsync(3_000);
    });
  }
}

beforeEach(() => {
  vi.useFakeTimers();
  FakeEventSource.instances = [];
  vi.stubGlobal('EventSource', FakeEventSource);
  Object.defineProperty(document, 'hidden', { value: false, configurable: true });
  vi.mocked(toast.warning).mockReset();
  vi.mocked(toast.dismiss).mockReset();
  probe = spyOnProbe().mockResolvedValue(alive);
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('useRealtimeEvents — catching up on what the stream missed', () => {
  it('refreshes the open booking detail on booking_changed', () => {
    const { stale } = mount();

    latest().emit('booking_changed');

    expect(stale()).not.toContain(false);
  });

  it('refreshes nothing when the stream opens for the first time', () => {
    const { stale } = mount();

    latest().onopen?.();

    expect(stale()).not.toContain(true);
  });

  it('refreshes booking data when the tab comes back', () => {
    const { stale } = mount();
    latest().onopen?.();

    setHidden(true);
    setHidden(false);
    latest().onopen?.();

    expect(stale()).not.toContain(false);
  });

  it('refreshes booking data when a retry reopens a dropped stream', async () => {
    const { stale } = mount();
    latest().onopen?.();

    await drop(1);
    latest().onopen?.();

    expect(stale()).not.toContain(false);
  });
});

describe('useRealtimeEvents — retries run out', () => {
  it('tells the user, and clears the notice once the stream is back', async () => {
    mount();

    await drop(3);
    expect(toast.warning).not.toHaveBeenCalled();
    await drop(1);

    expect(toast.warning).toHaveBeenCalledTimes(1);
    const options = vi.mocked(toast.warning).mock.calls[0]?.[1];
    const action = options?.action as unknown as { onClick: () => void };
    const before = FakeEventSource.instances.length;
    act(() => {
      action.onClick();
    });
    expect(FakeEventSource.instances).toHaveLength(before + 1);

    latest().onopen?.();
    expect(toast.dismiss).toHaveBeenCalledWith(options?.id);
  });

  it('retries by itself when the network returns', async () => {
    mount();
    await drop(4);
    const before = FakeEventSource.instances.length;

    act(() => {
      window.dispatchEvent(new Event('online'));
    });

    expect(FakeEventSource.instances).toHaveLength(before + 1);
  });
});

describe('useRealtimeEvents — nobody to tell', () => {
  it('stays quiet when the session is gone', async () => {
    mount();
    await drop(3);
    probe.mockResolvedValue(null);

    await drop(1);

    expect(toast.warning).not.toHaveBeenCalled();
  });

  it.each<[string, (view: ReturnType<typeof mount>) => void]>([
    [
      'the tab is hidden',
      () => {
        setHidden(true);
      },
    ],
    [
      'the page is unloading',
      () => {
        window.dispatchEvent(new Event('pagehide'));
      },
    ],
    [
      'the user left',
      (view) => {
        view.unmount();
      },
    ],
  ])('stays quiet when %s while the last failure is being checked', async (_name, interrupt) => {
    const view = mount();
    await drop(3);
    let fail: () => void = () => undefined;
    probe.mockImplementation(
      () =>
        new Promise((_resolve, reject) => {
          fail = () => {
            reject(new Error('offline'));
          };
        }),
    );

    await act(async () => {
      latest().onerror?.();
      interrupt(view);
      fail();
      await vi.advanceTimersByTimeAsync(3_000);
    });

    expect(toast.warning).not.toHaveBeenCalled();
  });
});

/** The server rotating the stream, as on the access token's schedule. */
async function expire() {
  await act(async () => {
    latest().emit('expired');
    latest().onerror?.();
    await vi.advanceTimersByTimeAsync(3_000);
  });
}

const refusal = () => new HTTPError(new Response(null, { status: 401 }), new Request('https://api.test'), {} as never);

describe('useRealtimeEvents — an expired stream whose refresh does not come back', () => {
  it('reconnects when the refresh failed for a reason unrelated to the session', async () => {
    vi.spyOn(ky, 'refreshAccessToken').mockRejectedValue(new TypeError('Failed to fetch'));
    mount();

    await expire();

    expect(FakeEventSource.instances).toHaveLength(2);
  });

  it('stays stopped and quiet when the refresh is refused', async () => {
    vi.spyOn(ky, 'refreshAccessToken').mockRejectedValue(refusal());
    mount();

    await expire();
    act(() => {
      window.dispatchEvent(new Event('online'));
    });

    expect(FakeEventSource.instances).toHaveLength(1);
    expect(toast.warning).not.toHaveBeenCalled();
  });

  // The probe's own refresh failing must not read as "signed out".
  it('keeps retrying a plain drop when the refresh behind the probe cannot be checked', async () => {
    probe.mockRestore();
    server.use(
      http.get('*/auth/me', () => HttpResponse.json({ error: 'unauthorized' }, { status: 401 })),
      http.post('*/auth/refresh', () => HttpResponse.json({ error: 'boom' }, { status: 503 })),
    );
    mount();

    await act(async () => {
      latest().onerror?.();
      await vi.advanceTimersByTimeAsync(20_000);
    });

    await vi.waitFor(() => {
      expect(FakeEventSource.instances).toHaveLength(2);
    });
  });
});

describe('useRealtimeEvents — an expired stream nobody waits for any more', () => {
  it.each<[string, (view: ReturnType<typeof mount>) => void]>([
    [
      'the tab is hidden',
      () => {
        setHidden(true);
      },
    ],
    [
      'the user left',
      (view) => {
        view.unmount();
      },
    ],
  ])('opens no stream when %s while the refresh is in flight', async (_name, interrupt) => {
    let done: () => void = () => undefined;
    vi.spyOn(ky, 'refreshAccessToken').mockImplementation(
      () =>
        new Promise((resolve) => {
          done = resolve;
        }),
    );
    const view = mount();

    await act(async () => {
      latest().emit('expired');
      latest().onerror?.();
      interrupt(view);
      done();
      await vi.advanceTimersByTimeAsync(0);
    });

    expect(FakeEventSource.instances).toHaveLength(1);
  });
});

describe('useRealtimeEvents — page restored from the back/forward cache', () => {
  it('reconnects and retries again', async () => {
    mount();
    act(() => {
      window.dispatchEvent(new Event('pagehide'));
      window.dispatchEvent(new Event('pageshow'));
    });
    expect(FakeEventSource.instances).toHaveLength(2);

    await drop(1);

    expect(FakeEventSource.instances).toHaveLength(3);
  });
});
