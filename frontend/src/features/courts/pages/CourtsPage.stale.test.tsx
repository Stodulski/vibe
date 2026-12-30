import { describe, it, expect, vi, afterEach } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider, createMemoryRouter } from 'react-router-dom';
import { queryClient } from '@/shared/lib/queryClient';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeConsumedHttpError } from '@/test/factories';
import { listCourts } from '@/shared/api/courts.api';
import CourtsPage from './CourtsPage';

vi.mock('@/shared/api/courts.api', () => ({ listCourts: vi.fn() }));
vi.mock('@/features/complex', () => ({ useSelectedComplex: () => ({ selectedComplexId: 'c1' }) }));

afterEach(() => {
  queryClient.clear();
});

describe('CourtsPage: a failed background refetch', () => {
  it('keeps what is on screen and warns', async () => {
    vi.mocked(listCourts).mockResolvedValue({ courts: [] });
    const router = createMemoryRouter([{ path: '*', element: <CourtsPage /> }]);
    render(
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>,
    );
    await screen.findByText(ES_AR.courts.noCourts);
    vi.mocked(listCourts).mockRejectedValue(await makeConsumedHttpError(500, {}));

    await act(async () => {
      await queryClient.invalidateQueries();
    });

    expect(await screen.findByText(ES_AR.common.staleDataNotice)).toBeInTheDocument();
    expect(screen.getByText(ES_AR.courts.noCourts)).toBeInTheDocument();
  });
});
