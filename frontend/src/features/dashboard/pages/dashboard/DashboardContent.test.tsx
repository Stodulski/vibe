import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { DashboardContent } from './DashboardContent';
import { makeComplex } from '@/test/factories';
import type { DashboardStats } from '@/shared/types/api.types';

vi.mock('@/features/dashboard', () => ({
  PaymentOverview: () => <div data-testid="payment-overview" />,
  TodayBookings: () => <div data-testid="today-bookings" />,
}));
vi.mock('../../components/LowStockAlert', () => ({ LowStockAlert: () => null }));
vi.mock('../../components/profile-checklist/ProfileChecklist', () => ({
  ProfileChecklist: () => <div data-testid="checklist" />,
}));
vi.mock('@/features/dashboard/components/RevenueChart', () => ({ default: () => null }));
vi.mock('@/features/dashboard/components/ClientInsightsCard', () => ({ default: () => null }));
vi.mock('@/features/dashboard/components/OccupancyHeatmap', () => ({ default: () => null }));

function renderContent(hasBookings: boolean | undefined) {
  const stats = { upcoming_bookings: [], has_bookings: hasBookings } as unknown as DashboardStats;
  return render(
    <DashboardContent
      stats={stats}
      selectedComplexId="c1"
      complex={makeComplex()}
      clientInsights={undefined}
      clientsLoading={false}
      clientsError={false}
      onRetryClients={vi.fn()}
      linkShared={false}
      onShare={vi.fn()}
    />,
  );
}

describe('DashboardContent', () => {
  // A complex with no bookings yet has nothing to show in today's panels or
  // the trends but zeros; the checklist's next step is what to do instead.
  it('shows only the checklist until the complex has a booking', () => {
    renderContent(false);

    expect(screen.getByTestId('checklist')).toBeInTheDocument();
    expect(screen.queryByTestId('payment-overview')).not.toBeInTheDocument();
    expect(screen.queryByTestId('today-bookings')).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Tendencias' })).not.toBeInTheDocument();
  });

  it.each([true, undefined])('shows the day panels and trends when has_bookings is %s', (hasBookings) => {
    renderContent(hasBookings);

    expect(screen.getByTestId('payment-overview')).toBeInTheDocument();
    expect(screen.getByTestId('today-bookings')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Tendencias' })).toBeInTheDocument();
  });
});
