import { describe, it, expect, vi } from 'vitest';
import { http, HttpResponse } from 'msw';
import { server } from '@/test/msw/server';
import { renderWithProviders, screen, waitFor } from '@/test/test-utils';
import { makeComplex } from '@/test/factories';
import { useSelectedComplex } from '@/features/complex';
import DashboardPage from './DashboardPage';

vi.mock('@/shared/hooks/usePageTitle', () => ({ usePageTitle: vi.fn() }));
vi.mock('@/features/complex/hooks/useSelectedComplex', () => ({ useSelectedComplex: vi.fn() }));
vi.mock('@/features/dashboard/hooks/useDashboardStats', () => ({
  useDashboardStats: () => ({ data: { upcoming_bookings: [] }, isLoading: false, isError: false, refetch: vi.fn() }),
}));
vi.mock('@/features/dashboard/hooks/useClientInsights', () => ({
  useClientInsights: () => ({ data: undefined, isLoading: false, isError: false, refetch: vi.fn() }),
}));
// The real checklist stays mounted inside the content: it subscribes to the same
// two queries, which is what could send a failed load back to the skeleton.
vi.mock('./dashboard/DashboardContent', async () => {
  const { ProfileChecklist } = await import('../components/profile-checklist/ProfileChecklist');
  return {
    DashboardContent: () => (
      <div data-testid="dashboard-content">
        <ProfileChecklist complex={makeComplex()} hasBookings linkShared onShare={vi.fn()} />
      </div>
    ),
  };
});

describe('DashboardPage waiting for the profile checklist', () => {
  it('leaves the skeleton, and stays out of it, when courts and opening hours fail to load', async () => {
    vi.mocked(useSelectedComplex).mockReturnValue({
      complex: makeComplex(),
      selectedComplexId: makeComplex().id,
    } as unknown as ReturnType<typeof useSelectedComplex>);
    const requests = vi.fn();
    const fail = () => {
      requests();
      return HttpResponse.json({ error: 'not found' }, { status: 404 });
    };
    server.use(http.get('*/complexes/:complexId/courts', fail), http.get('*/public/complexes/:slug', fail));

    renderWithProviders(<DashboardPage />);
    expect(screen.queryByTestId('dashboard-content')).not.toBeInTheDocument();

    expect(await screen.findByTestId('dashboard-content')).toBeInTheDocument();
    // Long enough for a skeleton/content loop to show as more requests.
    await new Promise((resolve) => setTimeout(resolve, 200));
    await waitFor(() => {
      expect(screen.getByTestId('dashboard-content')).toBeInTheDocument();
    });
    expect(requests.mock.calls.length).toBeLessThanOrEqual(4);
  });
});
