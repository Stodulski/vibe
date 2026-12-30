import { describe, it, expect, vi } from 'vitest';
import { act, renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createElement, type ReactNode } from 'react';
import { useSkipSeriesDate } from './useSkipSeriesDate';

vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }));
vi.mock('../api/bookingSeries.api', () => ({
  bookingSeriesApi: { skip: vi.fn().mockResolvedValue({ skipped: { date: '2026-12-29' } }) },
}));

describe('useSkipSeriesDate', () => {
  // The dialog closes from the caller's `onSuccess`, onto the grid.
  it('reports success only once the grid has refetched, and still succeeds if that fails', async () => {
    const queryClient = new QueryClient();
    let failRefetch: (reason: Error) => void = () => undefined;
    const refetch = new Promise<void>((_resolve, reject) => {
      failRefetch = reject;
    });
    const invalidate = vi.spyOn(queryClient, 'invalidateQueries').mockReturnValue(refetch);
    const wrapper = ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children);
    const { result } = renderHook(() => useSkipSeriesDate('c1'), { wrapper });
    const onSuccess = vi.fn();

    act(() => {
      result.current.mutate({ seriesId: 's1', date: '2026-12-29' }, { onSuccess });
    });
    await waitFor(() => {
      expect(invalidate).toHaveBeenCalled();
    });
    expect(onSuccess).not.toHaveBeenCalled();

    act(() => {
      failRefetch(new Error('offline'));
    });
    await waitFor(() => {
      expect(onSuccess).toHaveBeenCalled();
    });
    expect(result.current.isError).toBe(false);
  });
});
