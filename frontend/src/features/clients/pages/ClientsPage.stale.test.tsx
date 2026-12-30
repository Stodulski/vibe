import { describe, it, expect, vi, afterEach } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider, createMemoryRouter } from 'react-router-dom';
import { queryClient } from '@/shared/lib/queryClient';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeClient, makeConsumedHttpError } from '@/test/factories';
import { clientsApi } from '../api/clients.api';
import ClientsPage from './ClientsPage';

vi.mock('../api/clients.api', () => ({ clientsApi: { list: vi.fn() } }));
vi.mock('@/features/complex', () => ({ useSelectedComplex: () => ({ selectedComplexId: 'c1' }) }));
vi.mock('@/features/clients', async () => ({
  useClients: (await import('../hooks/useClients')).useClients,
  ClientGrid: ({ clients }: { clients: { first_name: string }[] }) => <p>{clients.map((c) => c.first_name)}</p>,
  ClientDetail: () => null,
  BlockClientModal: () => null,
  useClientActions: () => ({ updateClient: { isPending: false } }),
}));

/** An observer whose sentinel is always in view, as on a tall screen. */
class VisibleObserver {
  private readonly callback: (entries: { isIntersecting: boolean }[]) => void;
  constructor(callback: (entries: { isIntersecting: boolean }[]) => void) {
    this.callback = callback;
  }
  observe() {
    this.callback([{ isIntersecting: true }]);
  }
  disconnect() {
    /* nothing observed */
  }
}

const page = (hasMore: boolean) => ({
  clients: [makeClient({ first_name: 'Juana' })],
  metadata: { has_more: hasMore, next_cursor: 'next' },
});

function renderPage() {
  const router = createMemoryRouter([{ path: '*', element: <ClientsPage /> }]);
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

async function settle() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 50));
  });
}

afterEach(() => {
  queryClient.clear();
  vi.unstubAllGlobals();
});

describe('ClientsPage: a failed request with clients already on screen', () => {
  it('keeps the clients and warns when a background refetch fails', async () => {
    vi.mocked(clientsApi.list).mockReset().mockResolvedValue(page(false));
    renderPage();
    await screen.findByText('Juana');
    vi.mocked(clientsApi.list).mockRejectedValue(await makeConsumedHttpError(500, {}));

    await act(async () => {
      await queryClient.invalidateQueries();
    });

    expect(await screen.findByText(ES_AR.common.staleDataNotice)).toBeInTheDocument();
    expect(screen.getByText('Juana')).toBeInTheDocument();
  });

  // Keeping the grid keeps its scroll sentinel, which must not ask again on its own.
  it('does not loop on a next page that keeps failing', async () => {
    vi.stubGlobal('IntersectionObserver', VisibleObserver);
    const error = await makeConsumedHttpError(500, {});
    vi.mocked(clientsApi.list).mockReset().mockResolvedValueOnce(page(true)).mockRejectedValue(error);
    renderPage();

    await screen.findByText(ES_AR.common.staleDataNotice);
    await settle();

    expect(clientsApi.list).toHaveBeenCalledTimes(2);
  });
});
