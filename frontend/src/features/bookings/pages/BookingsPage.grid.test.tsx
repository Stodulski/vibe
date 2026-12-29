import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider, createMemoryRouter } from 'react-router-dom';
import { queryClient } from '@/shared/lib/queryClient';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeConsumedHttpError } from '@/test/factories';
import { bookingsApi } from '../api/bookings.api';
import { listCourts } from '@/shared/api/courts.api';
import BookingsPage from './BookingsPage';

vi.mock('@/features/complex', () => ({
  useSelectedComplex: () => ({ selectedComplexId: 'c1', complex: { id: 'c1', slug: 'club' } }),
  useSchedules: () => ({ data: [] }),
}));
vi.mock('../api/bookings.api', () => ({ bookingsApi: { list: vi.fn() } }));
const listBlockedSlots = vi.hoisted(() => vi.fn());
vi.mock('@/features/courts/api/courts.api', () => ({ courtsApi: { listBlockedSlots } }));
vi.mock('@/shared/api/courts.api', () => ({ listCourts: vi.fn() }));
// The grid itself is not under test, only whether the page shows it.
vi.mock('@/features/bookings/components/BookingCalendar', () => ({
  BookingCalendar: () => <div data-testid="grid" />,
}));
vi.mock('./bookings/BookingsPageModals', () => ({ BookingsPageModals: () => null }));
vi.mock('../components/UnscheduledMatchesNotice', () => ({ UnscheduledMatchesNotice: () => null }));

const noBlocks = { blocked_slots: [], fixed_blocks: [], event_blocks: [], match_blocks: [] };

function renderPage() {
  const router = createMemoryRouter([{ path: '*', element: <BookingsPage /> }]);
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

const sources = [
  ['the blocks', listBlockedSlots],
  ['the courts', vi.mocked(listCourts) as unknown as ReturnType<typeof vi.fn>],
] as const;

beforeEach(() => {
  vi.mocked(bookingsApi.list)
    .mockReset()
    .mockResolvedValue({ bookings: [], metadata: {} } as never);
  listBlockedSlots.mockReset().mockResolvedValue(noBlocks);
  vi.mocked(listCourts).mockReset().mockResolvedValue({ courts: [] });
});

afterEach(() => {
  queryClient.clear();
});

describe('BookingsPage: the grid and the data that occupies hours', () => {
  it.each(sources)('does not show the grid as ready while %s are loading', async (_name, api) => {
    api.mockReturnValue(new Promise(() => undefined));
    renderPage();

    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 50));
    });

    expect(screen.queryByTestId('grid')).not.toBeInTheDocument();
    expect(screen.getByRole('status', { name: ES_AR.common.loading })).toBeInTheDocument();
  });

  it.each(sources)('says so when %s fail, and retry asks for them again', async (_name, api) => {
    const error = await makeConsumedHttpError(404, {});
    api.mockRejectedValueOnce(error);
    renderPage();

    await userEvent.click(await screen.findByRole('button', { name: ES_AR.layout.retry }));

    expect(await screen.findByTestId('grid')).toBeInTheDocument();
    expect(api).toHaveBeenCalledTimes(2);
    expect(bookingsApi.list).toHaveBeenCalledTimes(1);
  });

  it('keeps the grid and warns when a background refetch fails', async () => {
    renderPage();
    await screen.findByTestId('grid');
    listBlockedSlots.mockRejectedValue(await makeConsumedHttpError(500, {}));

    await act(async () => {
      await queryClient.invalidateQueries();
    });

    expect(await screen.findByText(ES_AR.common.staleDataNotice)).toBeInTheDocument();
    expect(screen.getByTestId('grid')).toBeInTheDocument();
  });
});
