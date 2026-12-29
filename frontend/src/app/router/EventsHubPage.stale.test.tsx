import { describe, it, expect, vi, afterEach } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider, createMemoryRouter } from 'react-router-dom';
import { queryClient } from '@/shared/lib/queryClient';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeConsumedHttpError } from '@/test/factories';
import { eventsApi } from '@/features/events/api/events.api';
import { tournamentsApi } from '@/features/tournaments/api/tournaments.api';
import EventsHubPage from './EventsHubPage';

vi.mock('@/features/events/api/events.api', () => ({ eventsApi: { list: vi.fn() } }));
vi.mock('@/features/tournaments/api/tournaments.api', () => ({ tournamentsApi: { list: vi.fn() } }));
vi.mock('@/features/complex', () => ({
  useSelectedComplex: () => ({ selectedComplexId: 'c1', complex: { id: 'c1', slug: 'club' } }),
  useSchedules: () => ({ data: [] }),
}));
vi.mock('@/features/courts', () => ({ useCourts: () => ({ data: [] }) }));

afterEach(() => {
  queryClient.clear();
});

describe('EventsHubPage: a failed background refetch', () => {
  it('keeps what is on screen and warns', async () => {
    vi.mocked(eventsApi.list).mockResolvedValue({ events: [] });
    vi.mocked(tournamentsApi.list).mockResolvedValue({ tournaments: [] });
    const router = createMemoryRouter([{ path: '*', element: <EventsHubPage /> }]);
    render(
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>,
    );
    await screen.findByText(ES_AR.events.noUpcoming);
    vi.mocked(eventsApi.list).mockRejectedValue(await makeConsumedHttpError(500, {}));

    await act(async () => {
      await queryClient.invalidateQueries();
    });

    expect(await screen.findByText(ES_AR.common.staleDataNotice)).toBeInTheDocument();
    expect(screen.getByText(ES_AR.events.noUpcoming)).toBeInTheDocument();
  });
});
