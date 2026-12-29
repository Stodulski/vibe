import { describe, it, expect, vi, beforeEach } from 'vitest';
import { renderWithProviders, screen, waitFor } from '@/test/test-utils';
import { MPConnectCard } from './MPConnectCard';

const buildMPAuthUrl = vi.fn((..._args: unknown[]) => 'https://mp.test/auth?code=test');
vi.mock('@/shared/lib/mpAuth', () => ({
  createMPAuthAttempt: () =>
    Promise.resolve({ state: 'test-state', verifier: 'test-verifier', challenge: 'test-challenge' }),
  buildMPAuthUrl: (attempt: unknown, appId?: string) => buildMPAuthUrl(attempt, appId),
}));

let mockMpStatus: { connected: boolean; reconnect_required?: boolean; mp_user_id: string | null; app_id?: string } = {
  connected: false,
  mp_user_id: null,
};
let mockMpStatusIsError = false;
let mockMpStatusIsLoading = false;
const mockRefetch = vi.fn();

vi.mock('@tanstack/react-query', async () => {
  const actual = await vi.importActual('@tanstack/react-query');
  return {
    ...actual,
    useQuery: (opts: { queryKey: string[] }) => {
      if (opts.queryKey.some((k) => typeof k === 'string' && k.includes('mp-status'))) {
        if (mockMpStatusIsLoading) {
          return { data: undefined, isLoading: true, isError: false, refetch: mockRefetch };
        }
        if (mockMpStatusIsError) {
          return { data: undefined, isLoading: false, isError: true, refetch: mockRefetch };
        }
        return { data: mockMpStatus, isLoading: false, isError: false, refetch: mockRefetch };
      }
      return { data: undefined, isLoading: false, isError: false, refetch: mockRefetch };
    },
    useMutation: () => ({
      mutate: vi.fn(),
      isPending: false,
    }),
  };
});

describe('MPConnectCard', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockMpStatus = { connected: false, mp_user_id: null };
    mockMpStatusIsError = false;
    mockMpStatusIsLoading = false;
    sessionStorage.clear();
  });

  // The app id the API can actually exchange a code with comes from
  // GET .../mp/status, not the client's own build-time env value — a client
  // built against a stale id could send the seller through an authorization
  // the API cannot complete.
  it('builds the auth URL with the app_id from mp/status', async () => {
    mockMpStatus = { connected: false, mp_user_id: null, app_id: 'app-from-server' };
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);
    await waitFor(() => {
      expect(buildMPAuthUrl).toHaveBeenCalledWith(expect.objectContaining({ state: 'test-state' }), 'app-from-server');
    });
  });

  it('renders not connected status when disconnected', async () => {
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);
    // Narrowed to the status text alone: once the auth URL resolves, the
    // connect button's own label also matches a broader "conectar" pattern,
    // which made this ambiguous once ConnectAction stopped rendering nothing
    // during the brief window before the URL is ready (see ConnectAction.tsx).
    await waitFor(() => {
      expect(screen.getByText(/no conectado/i)).toBeInTheDocument();
    });
  });

  it('renders connect button when not connected', async () => {
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);
    await waitFor(() => {
      expect(screen.getByRole('link', { name: /conectar/i })).toBeInTheDocument();
    });
  });

  it('renders connected status with user id', async () => {
    mockMpStatus = { connected: true, mp_user_id: 'MP-123456' };
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);
    await waitFor(() => {
      expect(screen.getByText(/conectado/i)).toBeInTheDocument();
      expect(screen.getByText(/MP-123456/)).toBeInTheDocument();
    });
  });

  it('renders disconnect button when connected', async () => {
    mockMpStatus = { connected: true, mp_user_id: 'MP-123456' };
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: /desconectar/i })).toBeInTheDocument();
    });
  });

  it('renders zero cost info badge', async () => {
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);
    await waitFor(() => {
      expect(screen.getByText(/sin cargos adicionales de la plataforma/i)).toBeInTheDocument();
    });
  });

  // Finding M9: a failed `mp/status` used to leave `mpStatus` `undefined`,
  // which reads exactly like "not connected" — the owner saw a disabled
  // "Conectar" button with no indication anything had gone wrong.
  it('renders an error state with retry when the status query fails, not "no conectado"', () => {
    mockMpStatusIsError = true;
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);

    expect(screen.queryByText(/no conectado/i)).not.toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /conectar/i })).not.toBeInTheDocument();

    const retryButton = screen.getByRole('button', { name: /actualizar/i });
    retryButton.click();
    expect(mockRefetch).toHaveBeenCalledTimes(1);
  });
});

describe('MPConnectCard OAuth attempt', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockMpStatus = { connected: false, mp_user_id: null };
    mockMpStatusIsError = false;
    mockMpStatusIsLoading = false;
    sessionStorage.clear();
  });

  // The attempt is only persisted when the owner clicks; merely showing the
  // card (and every status refetch) must leave nothing in sessionStorage.
  it('writes nothing to sessionStorage until the connect link is clicked', async () => {
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);
    await waitFor(() => {
      expect(screen.getByRole('link', { name: /conectar/i })).toBeInTheDocument();
    });
    expect(sessionStorage.length).toBe(0);
  });
});

describe('MPConnectCard dropped connection', () => {
  // The owner whose connection Mercado Pago dropped must not read "not
  // connected", as if it had never been set up, and gets the link to fix it.
  it('asks for a reconnect when Mercado Pago dropped the connection', async () => {
    mockMpStatus = { connected: false, reconnect_required: true, mp_user_id: null };
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);

    expect(await screen.findByRole('link', { name: 'Volver a conectar Mercado Pago' })).toBeInTheDocument();
    expect(screen.getByText('Se perdió la conexión con Mercado Pago')).toBeInTheDocument();
    expect(screen.queryByText(/no conectado/i)).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Desconectar' })).toBeInTheDocument();
  });

  // Mercado Pago can refuse the renewal weeks before the current access expires.
  // The owner was emailed to connect again, so the card must offer it, without
  // saying payments already stopped.
  it('offers the reconnect while payments still work', async () => {
    mockMpStatus = { connected: true, reconnect_required: true, mp_user_id: '123' };
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);

    expect(await screen.findByRole('link', { name: 'Volver a conectar Mercado Pago' })).toBeInTheDocument();
    expect(screen.getByText(/siguen funcionando por ahora/i)).toBeInTheDocument();
    expect(screen.queryByText('Se perdió la conexión con Mercado Pago')).not.toBeInTheDocument();
  });

  it('offers no reconnect on a good connection', async () => {
    mockMpStatus = { connected: true, reconnect_required: false, mp_user_id: '123' };
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);

    expect(await screen.findByRole('button', { name: 'Desconectar' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /conectar mercado pago/i })).not.toBeInTheDocument();
  });
});

describe('MPConnectCard release period tutorial', () => {
  // The release period is changed in Mercado Pago, not in Vibe, so the card
  // links to the landing tutorial that walks through it, in a new tab.
  it.each([
    ['connected', { connected: true, mp_user_id: '123' }],
    ['not connected', { connected: false, mp_user_id: null }],
  ])('links to the release period tutorial when %s', async (_label, status) => {
    mockMpStatus = status;
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);

    const link = await screen.findByRole('link', { name: 'Cómo cambiar el plazo de acreditación' });
    expect(link).toHaveAttribute('href', 'https://vibe.com.ar/tutoriales/plazo-de-acreditacion-mercado-pago');
    expect(link).toHaveAttribute('target', '_blank');
    expect(link).toHaveAttribute('rel', 'noopener noreferrer');
  });
});

describe('MPConnectCard loading', () => {
  beforeEach(() => {
    mockMpStatusIsLoading = false;
  });

  // While mp/status loads the owner gets no connect link yet: an OAuth attempt
  // must not start before the connection status is known.
  it('offers no connect link while mp/status loads', () => {
    mockMpStatusIsLoading = true;
    renderWithProviders(<MPConnectCard complexId="c1" province="Buenos Aires" />);

    expect(screen.queryByRole('link', { name: /conectar/i })).not.toBeInTheDocument();
  });
});
