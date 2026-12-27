import { describe, it, expect } from 'vitest';
import { renderHook, waitFor } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { server } from '@/test/msw/server';
import { createWrapper } from '@/test/test-utils';
import { useRevenueChart } from './useRevenueChart';

function serveRevenue() {
  server.use(
    http.get('*/complexes/:complexId/stats/revenue', ({ params }) =>
      HttpResponse.json({ revenue: [{ date: '2026-12-01', amount: params.complexId === 'c1' ? 100 : 200 }] }),
    ),
  );
}

describe('useRevenueChart', () => {
  it('keeps the figures while the other period loads, but never across complexes', async () => {
    serveRevenue();
    const { result, rerender } = renderHook(
      ({ complexId, period }: { complexId: string; period: 'week' | 'month' }) => useRevenueChart(complexId, period),
      { wrapper: createWrapper(), initialProps: { complexId: 'c1', period: 'week' as 'week' | 'month' } },
    );
    await waitFor(() => {
      expect(result.current.data).toHaveLength(1);
    });

    rerender({ complexId: 'c1', period: 'month' });
    expect(result.current.isPlaceholderData).toBe(true);
    expect(result.current.data?.[0]?.amount).toBe(100);

    rerender({ complexId: 'c2', period: 'month' });
    expect(result.current.data).toBeUndefined();
  });
});
