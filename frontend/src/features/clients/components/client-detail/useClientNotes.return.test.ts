import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { act, renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createElement, type ReactNode } from 'react';
import { makeClient, makeConsumedHttpError } from '@/test/factories';
import { ES_AR } from '@/shared/i18n/es_AR';
import type { Client } from '@/shared/types/api.types';
import { clientsApi } from '../../api/clients.api';
import { useClient } from '../../hooks/useClient';
import { useClientNotes } from './useClientNotes';

vi.mock('../../api/clients.api', () => ({ clientsApi: { update: vi.fn(), getById: vi.fn() } }));
vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }));

const shown = makeClient({ id: 'cl1', notes: 'nota original' });
const other = makeClient({ id: 'cl2', notes: 'nota de B' });

/** Keeps the cache entries of clients that are not on screen, as the app does. */
function createCachingWrapper() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false, staleTime: 60_000 } } });
  return ({ children }: { children: ReactNode }) =>
    createElement(QueryClientProvider, { client: queryClient }, children);
}

async function sent() {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(2_000);
  });
  return vi.mocked(clientsApi.update).mock.calls;
}

/** As `ClientDetail` wires it: the detail query wins over the list's snapshot. */
async function renderSheet() {
  const view = renderHook(
    ({ listed }: { listed: Client }) => {
      const { data } = useClient('c1', listed.id);
      return { ...useClientNotes('c1', data?.client ?? listed), loaded: !!data };
    },
    { wrapper: createCachingWrapper(), initialProps: { listed: shown } },
  );
  await waitFor(() => {
    expect(view.result.current.loaded).toBe(true);
  });
  return view;
}

async function typeThenLeaveAndReturn(view: Awaited<ReturnType<typeof renderSheet>>) {
  act(() => {
    view.result.current.onNotesChange('paga en efectivo');
  });
  view.rerender({ listed: other });
  await sent();
  view.rerender({ listed: shown });
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.mocked(clientsApi.update).mockReset().mockResolvedValue({ client: shown });
  vi.mocked(clientsApi.getById).mockImplementation((_complex, id) =>
    Promise.resolve({ client: id === 'cl2' ? other : shown, recent_bookings: [] }),
  );
});

afterEach(() => {
  vi.useRealTimers();
});

describe('useClientNotes — coming back to a client', () => {
  it('shows the note just typed while its save is still on the way', async () => {
    vi.mocked(clientsApi.update).mockReturnValue(new Promise(() => undefined));
    const view = await renderSheet();

    await typeThenLeaveAndReturn(view);

    expect(view.result.current.notes).toBe('paga en efectivo');
  });

  it('offers the note again when saving it on the way out failed', async () => {
    vi.mocked(clientsApi.update).mockRejectedValueOnce(await makeConsumedHttpError(500, {}));
    const view = await renderSheet();

    await typeThenLeaveAndReturn(view);

    expect(view.result.current.notes).toBe('paga en efectivo');
    expect(view.result.current.saveError).toBe(ES_AR.clients.notesSaveError);
    act(() => {
      view.result.current.retrySave();
    });
    expect(await sent()).toHaveLength(2);
    expect(view.result.current.saveError).toBeUndefined();
  });

  it('does not send a newer note until the older one has been answered', async () => {
    let answer: () => void = () => undefined;
    vi.mocked(clientsApi.update).mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          answer = () => {
            resolve({ client: makeClient() });
          };
        }),
    );
    const view = await renderSheet();
    act(() => {
      view.result.current.onNotesChange('primera');
    });
    await sent();
    act(() => {
      view.result.current.onNotesChange('segunda');
    });
    expect(await sent()).toHaveLength(1);

    act(() => {
      answer();
    });

    expect(await sent()).toHaveLength(2);
  });

  it('still offers a failed note after a long while elsewhere', async () => {
    vi.mocked(clientsApi.update).mockRejectedValueOnce(await makeConsumedHttpError(500, {}));
    const view = await renderSheet();
    act(() => {
      view.result.current.onNotesChange('paga en efectivo');
    });
    view.rerender({ listed: other });
    await sent();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(11 * 60_000);
    });

    view.rerender({ listed: shown });

    expect(view.result.current.notes).toBe('paga en efectivo');
  });
});

describe('useClientNotes — with a newer note waiting behind an older one', () => {
  /** The server's note, and the answer to the first save, held until `settle` runs. */
  async function queueTwoNotes(settleFirst: () => Promise<{ client: Client }>) {
    let settle: () => void = () => undefined;
    let stored = shown;
    vi.mocked(clientsApi.getById).mockImplementation((_complex, id) =>
      Promise.resolve({ client: id === 'cl2' ? other : stored, recent_bookings: [] }),
    );
    vi.mocked(clientsApi.update)
      .mockImplementationOnce(() =>
        new Promise<void>((resolve) => {
          settle = resolve;
        }).then(async () => {
          const saved = await settleFirst();
          stored = saved.client;
          return saved;
        }),
      )
      .mockImplementationOnce(() => new Promise(() => undefined));
    const view = await renderSheet();
    for (const note of ['primera', 'segunda']) {
      act(() => {
        view.result.current.onNotesChange(note);
      });
      await sent();
    }
    act(() => {
      settle();
    });
    expect(await sent()).toHaveLength(2);
    view.rerender({ listed: other });
    view.rerender({ listed: shown });
    return view;
  }

  it('keeps the newer note when the older save fails', async () => {
    const error = await makeConsumedHttpError(500, {});
    const view = await queueTwoNotes(() => Promise.reject(error));

    expect(view.result.current.notes).toBe('segunda');
    expect(view.result.current.saveError).toBeUndefined();
  });

  it('keeps the newer note when the older save lands and would refetch', async () => {
    const view = await queueTwoNotes(() => Promise.resolve({ client: { ...shown, notes: 'primera' } }));

    expect(view.result.current.notes).toBe('segunda');
  });
});
