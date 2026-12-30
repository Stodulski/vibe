import { describe, it, expect, vi } from 'vitest';
import { renderHook, waitFor } from '@testing-library/react';
import { useMonthlyReport } from './useMonthlyReport';
import { createQueryWrapper } from '@/test/test-utils';

vi.mock('../api/dashboard.api', () => ({
  dashboardApi: {
    getMonthlyReport: vi.fn((id: string, month: number) =>
      month === 11 ? Promise.resolve({ report: `${id} november` }) : new Promise(() => undefined),
    ),
  },
}));

describe('useMonthlyReport', () => {
  it("holds the previous month while the next loads, but never another complex's", async () => {
    const { result, rerender } = renderHook(({ id, month }) => useMonthlyReport(id, month, 2026), {
      initialProps: { id: 'c1', month: 11 },
      wrapper: createQueryWrapper(),
    });
    await waitFor(() => {
      expect(result.current.data).toBe('c1 november');
    });

    rerender({ id: 'c1', month: 12 });
    expect(result.current.data).toBe('c1 november');
    expect(result.current.isPlaceholderData).toBe(true);

    rerender({ id: 'c2', month: 12 });
    expect(result.current.data).toBeUndefined();
  });
});
