import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createElement, type ReactNode } from 'react';
import { makeClient } from '@/test/factories';
import { clientsApi } from '../../api/clients.api';
import { useClientNotes } from './useClientNotes';

vi.mock('../../api/clients.api', () => ({ clientsApi: { update: vi.fn(), getById: vi.fn() } }));
vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }));

const shown = makeClient({ id: 'cl1', notes: 'nota original' });

function renderNotes() {
  const queryClient = new QueryClient();
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(QueryClientProvider, { client: queryClient }, children);
  return renderHook(() => useClientNotes('c1', shown), { wrapper }).result;
}

/** Lets promises settle, with no time for the debounce to run. */
async function settle() {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(0);
  });
}

async function leave(how: 'hide' | 'close') {
  if (how === 'close') window.dispatchEvent(new Event('pagehide'));
  else {
    Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true });
    document.dispatchEvent(new Event('visibilitychange'));
    Reflect.deleteProperty(document, 'visibilityState');
  }
  await settle();
}

const sentNotes = () => vi.mocked(clientsApi.update).mock.calls.map(([, , data]) => data.notes);

beforeEach(() => {
  vi.useFakeTimers();
  vi.mocked(clientsApi.update).mockReset().mockResolvedValue({ client: shown });
});

afterEach(() => {
  vi.useRealTimers();
});

describe('useClientNotes — leaving the page', () => {
  it.each(['hide', 'close'] as const)('sends the note just typed on %s, once', async (how) => {
    const result = renderNotes();
    act(() => {
      result.current.onNotesChange('paga en efectivo');
    });
    await leave(how);
    expect(sentNotes()).toEqual(['paga en efectivo']);

    await act(async () => {
      await vi.advanceTimersByTimeAsync(2_000);
    });
    expect(sentNotes()).toHaveLength(1);
  });

  it('sends nothing when no note is waiting', async () => {
    renderNotes();
    await leave('close');
    expect(sentNotes()).toEqual([]);
  });

  it.each([0, 1_000])(
    'sends the newest note past an older save still on its way (%i ms after typing)',
    async (waited) => {
      vi.mocked(clientsApi.update).mockReturnValue(new Promise(() => undefined));
      const result = renderNotes();
      act(() => {
        result.current.onNotesChange('primera');
      });
      await act(async () => {
        await vi.advanceTimersByTimeAsync(1_000);
      });
      act(() => {
        result.current.onNotesChange('segunda');
      });
      await act(async () => {
        await vi.advanceTimersByTimeAsync(waited);
      });
      expect(sentNotes()).toEqual(['primera']);

      await leave('close');

      expect(sentNotes()).toEqual(['primera', 'segunda']);
    },
  );
});
