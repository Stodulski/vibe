import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { http, HttpResponse } from 'msw';
import { server } from '@/test/msw/server';
import CashSellPage from './CashSellPage';
import { useSelectedComplex } from '@/features/complex/hooks/useSelectedComplex';
import { useCashSession } from '@/shared/hooks/useCashSession';
import { useProducts } from '@/shared/hooks/useProducts';
import { makeCashSession, makeProduct } from '@/test/factories';
import { ES_AR } from '@/shared/i18n/es_AR';

vi.mock('@/features/complex/hooks/useSelectedComplex', () => ({ useSelectedComplex: vi.fn() }));
vi.mock('@/shared/hooks/useCashSession', () => ({ useCashSession: vi.fn() }));
vi.mock('@/shared/hooks/useProducts', () => ({ useProducts: vi.fn() }));
vi.mock('../hooks/useBookingsDue', () => ({
  useBookingsDue: () => ({
    data: undefined,
    isSuccess: false,
    isLoading: false,
    isError: false,
    dataUpdatedAt: 0,
    refetch: vi.fn(),
  }),
}));

function mockClosed() {
  vi.mocked(useCashSession).mockReturnValue({
    data: undefined,
    isLoading: false,
    isError: true,
    isClosed: true,
    isRealError: false,
    refetch: vi.fn(),
  } as unknown as ReturnType<typeof useCashSession>);
}

function mockLoading() {
  vi.mocked(useCashSession).mockReturnValue({
    data: undefined,
    isLoading: true,
    isError: false,
    isClosed: false,
    isRealError: false,
    refetch: vi.fn(),
  } as unknown as ReturnType<typeof useCashSession>);
}

function mockRealError() {
  vi.mocked(useCashSession).mockReturnValue({
    data: undefined,
    isLoading: false,
    isError: true,
    isClosed: false,
    isRealError: true,
    refetch: vi.fn(),
  } as unknown as ReturnType<typeof useCashSession>);
}

function mockOpen() {
  const session = makeCashSession();
  vi.mocked(useCashSession).mockReturnValue({
    data: {
      cash_session: session,
      summary: { opening_cash: 0, expected_cash: 0, movement_totals: [], booking_payments: [] },
    },
    isLoading: false,
    isError: false,
    isClosed: false,
    isRealError: false,
    refetch: vi.fn(),
  } as unknown as ReturnType<typeof useCashSession>);
}

/** Same stub as `ClientGrid.test.tsx`'s `mockViewport`: forces `useMediaQuery` without touching the real viewport. */
function mockViewport(matches: boolean) {
  const spy = vi.spyOn(window, 'matchMedia').mockReturnValue({
    matches,
    media: '',
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
  } as unknown as MediaQueryList);
  return () => {
    spy.mockRestore();
  };
}

function renderPage() {
  server.use(
    http.get('*/complexes/:complexId/sales', () => HttpResponse.json({ sales: [], metadata: { has_more: false } })),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter>
        <CashSellPage />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe('CashSellPage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(useSelectedComplex).mockReturnValue({
      complex: { id: 'c1' },
      selectedComplexId: 'c1',
    } as unknown as ReturnType<typeof useSelectedComplex>);
    vi.mocked(useProducts).mockReturnValue({
      data: { products: [] },
      isLoading: false,
      isError: false,
      isSuccess: true,
      refetch: vi.fn(),
    } as unknown as ReturnType<typeof useProducts>);
  });

  it('shows the closed-till gate with a link to Turno when no session is open', () => {
    mockClosed();
    renderPage();
    expect(screen.getByText('Abrir la caja para vender')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ir a la caja' })).toHaveAttribute('href', '/cash');
  });

  it('shows a loading skeleton while the session query is in flight', () => {
    mockLoading();
    renderPage();
    expect(screen.getByRole('status')).toBeInTheDocument();
    expect(screen.queryByText('Abrir la caja para vender')).not.toBeInTheDocument();
  });

  it('shows the full-screen load error only when there is nothing cached', () => {
    mockRealError();
    renderPage();
    expect(screen.getByText('No se pudo cargar el catálogo')).toBeInTheDocument();
  });

  it('shows the product grid once the till is open, and tapping a tile adds it to the cart', async () => {
    const user = userEvent.setup();
    vi.mocked(useProducts).mockReturnValue({
      data: { products: [makeProduct({ id: 'p1', name: 'Agua', price: 100000 })] },
      isLoading: false,
      isError: false,
      isSuccess: true,
      refetch: vi.fn(),
    } as unknown as ReturnType<typeof useProducts>);
    mockOpen();
    const restoreViewport = mockViewport(true);
    renderPage();

    expect(screen.getByRole('button', { name: 'Agua' })).toBeInTheDocument();
    expect(screen.getByText('El carrito está vacío. Tocar un producto para agregarlo.')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Agua' }));

    expect(screen.queryByText('El carrito está vacío. Tocar un producto para agregarlo.')).not.toBeInTheDocument();
    expect(screen.getByTestId('sell-cart-total')).toHaveTextContent('$1.000');
    restoreViewport();
  });
});

describe('CashSellPage catalog before the products arrive', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(useSelectedComplex).mockReturnValue({
      complex: { id: 'c1' },
      selectedComplexId: 'c1',
    } as unknown as ReturnType<typeof useSelectedComplex>);
    mockOpen();
  });

  function mockProducts(state: { isPending: boolean; isError: boolean; data?: { products: never[] } }) {
    const refetch = vi.fn();
    vi.mocked(useProducts).mockReturnValue({
      data: undefined,
      isLoading: state.isPending,
      isSuccess: !!state.data,
      refetch,
      ...state,
    } as unknown as ReturnType<typeof useProducts>);
    return refetch;
  }

  it('does not call the catalog empty while the products are still loading', () => {
    mockProducts({ isPending: true, isError: false });
    renderPage();
    expect(screen.queryByText(ES_AR.cash.sellEmptyCatalog)).not.toBeInTheDocument();
  });

  it('offers a retry, not an empty catalog, when the products cannot be loaded', async () => {
    const user = userEvent.setup();
    const refetch = mockProducts({ isPending: false, isError: true });
    renderPage();
    expect(screen.queryByText(ES_AR.cash.sellEmptyCatalog)).not.toBeInTheDocument();
    expect(screen.getByText(ES_AR.products.loadError)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: ES_AR.layout.retry }));
    expect(refetch).toHaveBeenCalled();
  });

  it('still shows the empty catalog when the complex has no products', () => {
    mockProducts({ isPending: false, isError: false, data: { products: [] } });
    renderPage();
    expect(screen.getByText(ES_AR.cash.sellEmptyCatalog)).toBeInTheDocument();
  });
});
