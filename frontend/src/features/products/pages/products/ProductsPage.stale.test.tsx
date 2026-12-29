import { describe, it, expect, vi, afterEach } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';
import { RouterProvider, createMemoryRouter } from 'react-router-dom';
import { queryClient } from '@/shared/lib/queryClient';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeConsumedHttpError } from '@/test/factories';
import ProductsPage from '../ProductsPage';

const list = vi.fn();
vi.mock('@/shared/hooks/useProducts', async () => {
  const { useQuery } = await import('@tanstack/react-query');
  return { useProducts: () => useQuery({ queryKey: ['products-test'], queryFn: () => list() as Promise<unknown> }) };
});
vi.mock('@/features/complex/hooks/useSelectedComplex', () => ({
  useSelectedComplex: () => ({ selectedComplexId: 'c1' }),
}));
vi.mock('./ProductsPageDialogs', () => ({ ProductsPageDialogs: () => null }));

afterEach(() => {
  queryClient.clear();
});

describe('ProductsPage: a failed background refetch', () => {
  it('keeps what is on screen and warns', async () => {
    list.mockResolvedValue({ products: [] });
    const router = createMemoryRouter([{ path: '*', element: <ProductsPage /> }]);
    render(
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>,
    );
    await screen.findByText(ES_AR.products.emptyTitle);
    list.mockRejectedValue(await makeConsumedHttpError(500, {}));

    await act(async () => {
      await queryClient.invalidateQueries();
    });

    expect(await screen.findByText(ES_AR.common.staleDataNotice)).toBeInTheDocument();
    expect(screen.getByText(ES_AR.products.emptyTitle)).toBeInTheDocument();
  });
});
