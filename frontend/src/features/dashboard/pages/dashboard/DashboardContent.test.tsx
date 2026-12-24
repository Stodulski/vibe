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
  // A complex with no bookings yet still gets its panels, at zero, next to the checklist.
  it.each([true, false, undefined])('shows the day panels and trends when has_bookings is %s', (hasBookings) => {
    renderContent(hasBookings);

    expect(screen.getByTestId('checklist')).toBeInTheDocument();
    expect(screen.getByTestId('payment-overview')).toBeInTheDocument();
    expect(screen.getByTestId('today-bookings')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Tendencias' })).toBeInTheDocument();
  });
});
