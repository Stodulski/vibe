import { describe, it, expect, vi, afterEach } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';
import { queryClient } from '@/shared/lib/queryClient';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeConsumedHttpError } from '@/test/factories';
import { dashboardApi } from '../api/dashboard.api';
import { useClientInsights } from '../hooks/useClientInsights';
import OccupancyHeatmap from './OccupancyHeatmap';
import RevenueChart from './RevenueChart';
import ClientInsightsCard from './ClientInsightsCard';

vi.mock('../api/dashboard.api', () => ({
  dashboardApi: { getOccupancy: vi.fn(), getRevenue: vi.fn(), getClientInsights: vi.fn() },
}));
vi.mock('../hooks/useDashboardClientDetail', () => ({ useDashboardClientDetail: () => ({}) }));
vi.mock('./revenue-chart/ChartBody', () => ({
  ChartBody: ({ state }: { state: { status: string } }) => <p>chart {state.status}</p>,
}));

function Insights() {
  const query = useClientInsights('c1');
  return (
    <ClientInsightsCard
      data={query.data}
      isLoading={query.isLoading}
      isError={query.isError}
      onRetry={() => undefined}
      complexId="c1"
    />
  );
}

afterEach(() => {
  queryClient.clear();
});

describe('dashboard cards: a failed background refetch', () => {
  it.each([
    ['the occupancy heatmap', <OccupancyHeatmap key="o" complexId="c1" />],
    ['the revenue chart', <RevenueChart key="r" complexId="c1" />],
    ['the clients card', <Insights key="c" />],
  ])('leaves %s on screen', async (_name, card) => {
    vi.mocked(dashboardApi.getOccupancy).mockResolvedValue({ occupancy: [] });
    vi.mocked(dashboardApi.getRevenue).mockResolvedValue({ revenue: [] });
    vi.mocked(dashboardApi.getClientInsights).mockResolvedValue({ clients: null } as never);
    const error = await makeConsumedHttpError(500, {});
    render(<QueryClientProvider client={queryClient}>{card}</QueryClientProvider>);
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 20));
    });
    vi.mocked(dashboardApi.getOccupancy).mockRejectedValue(error);
    vi.mocked(dashboardApi.getRevenue).mockRejectedValue(error);
    vi.mocked(dashboardApi.getClientInsights).mockRejectedValue(error);

    await act(async () => {
      await queryClient.invalidateQueries();
      await new Promise((resolve) => setTimeout(resolve, 20));
    });

    expect(screen.queryByText(ES_AR.common.loadError)).not.toBeInTheDocument();
    expect(screen.queryByText('chart error')).not.toBeInTheDocument();
  });
});
