import { describe, it, expect, vi, afterEach } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider, createMemoryRouter } from 'react-router-dom';
import { queryClient } from '@/shared/lib/queryClient';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeConsumedHttpError } from '@/test/factories';
import { dashboardApi } from '../api/dashboard.api';
import DashboardPage from './DashboardPage';

vi.mock('../api/dashboard.api', () => ({ dashboardApi: { getStats: vi.fn(), getClientInsights: vi.fn() } }));
vi.mock('@/features/complex', () => ({
  useSelectedComplex: () => ({ selectedComplexId: 'c1', complex: null }),
}));
vi.mock('../components/profile-checklist/useProfileChecklistLoading', () => ({
  useProfileChecklistLoading: () => false,
}));
// The cards below the stats are not under test, only whether the page keeps them.
vi.mock('./dashboard/DashboardContent', () => ({ DashboardContent: () => <p>panel</p> }));

afterEach(() => {
  queryClient.clear();
});

describe('DashboardPage: a failed background refetch', () => {
  it('keeps what is on screen and warns', async () => {
    vi.mocked(dashboardApi.getStats).mockResolvedValue({ stats: {} } as never);
    vi.mocked(dashboardApi.getClientInsights).mockResolvedValue({ clients: {} } as never);
    const router = createMemoryRouter([{ path: '*', element: <DashboardPage /> }]);
    render(
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>,
    );
    await screen.findByText('panel');
    vi.mocked(dashboardApi.getStats).mockRejectedValue(await makeConsumedHttpError(500, {}));

    await act(async () => {
      await queryClient.invalidateQueries();
    });

    expect(await screen.findByText(ES_AR.common.staleDataNotice)).toBeInTheDocument();
    expect(screen.getByText('panel')).toBeInTheDocument();
  });
});
