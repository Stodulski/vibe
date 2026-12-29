import { describe, it, expect, vi, beforeEach } from 'vitest';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { renderHook, waitFor } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { server } from '@/test/msw/server';
import { makeUser } from '@/test/factories';
import { queryKeys } from '@/shared/lib/queryKeys';

const mockSentrySetUser = vi.fn();
// The facade, not the SDK: reporting goes through
// `shared/lib/observability`, which queues until `@sentry/react` has
// finished loading off the critical path.
vi.mock('@/shared/lib/observability', () => ({
  setUser: (user: unknown) => {
    mockSentrySetUser(user);
  },
  captureException: vi.fn(),
}));

vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn(), loading: vi.fn(), dismiss: vi.fn() } }));

const { identifySession, setSessionUser } = await import('./session');
const { useAuth } = await import('./useAuth');
const { useUpdateProfile } = await import('./useUpdateProfile');
const { useLogout } = await import('./useLogout');

function makeClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 }, mutations: { retry: false } } });
}

function wrapperFor(queryClient: QueryClient) {
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={['/settings']}>{children}</MemoryRouter>
      </QueryClientProvider>
    );
  };
}

beforeEach(() => {
  mockSentrySetUser.mockClear();
});

// OBS-05 used to be the store's `setUser`. Moving the user into the query
// cache moved this with it: Sentry still learns who is signed in, and still
// learns nothing else about them.
describe('identifySession', () => {
  it('tells Sentry the signed-in id and nothing else', () => {
    identifySession(makeUser({ id: 'u-7', email: 'juan@test.com', first_name: 'Juan' }));
    expect(mockSentrySetUser).toHaveBeenCalledWith({ id: 'u-7' });
  });

  it('clears the Sentry user for a session that resolved to nobody', () => {
    identifySession(null);
    expect(mockSentrySetUser).toHaveBeenCalledWith(null);
  });
});

describe('the session cache (DATA-11)', () => {
  it('is what useAuth reports once a login seeds it, with no request of its own', () => {
    const queryClient = makeClient();
    setSessionUser(queryClient, makeUser({ id: 'u-1', first_name: 'Ana' }));

    const { result } = renderHook(() => useAuth(), { wrapper: wrapperFor(queryClient) });

    expect(result.current.user?.first_name).toBe('Ana');
    expect(result.current.isAuthenticated).toBe(true);
  });

  it('is written through by a profile update, so the screen shows the new name at once', async () => {
    const queryClient = makeClient();
    setSessionUser(queryClient, makeUser({ id: 'u-1', first_name: 'Ana' }));
    server.use(
      http.put('*/auth/me', () =>
        HttpResponse.json({
          user: makeUser({ id: 'u-1', first_name: 'Anabel' }),
          pending_email: null,
          email_change: 'none',
        }),
      ),
    );

    const wrapper = wrapperFor(queryClient);
    const { result } = renderHook(() => ({ auth: useAuth(), update: useUpdateProfile() }), { wrapper });

    result.current.update.mutate({
      first_name: 'Anabel',
      last_name: 'Perez',
      email: 'ana@test.com',
      phone: '1155550000',
    });

    await waitFor(() => {
      expect(result.current.auth.user?.first_name).toBe('Anabel');
    });
  });
});

// A sibling describe, not nested in the one above: max-lines-per-function
// counts a describe callback's whole body.
describe('the session cache (DATA-11), email change and logout', () => {
  // SEC-01: `PUT /auth/me` with a different `email` never changes it — it
  // creates a pending confirmation request instead. The cache must reflect
  // that: the user's `email` stays put, and `pendingEmail` carries the
  // requested address so the profile screen can show it.
  it('keeps the user email unchanged and exposes pending_email when an email change is requested', async () => {
    const queryClient = makeClient();
    const currentUser = makeUser({ id: 'u-1', email: 'ana@test.com' });
    setSessionUser(queryClient, currentUser);
    server.use(
      http.put('*/auth/me', () =>
        HttpResponse.json({ user: currentUser, pending_email: 'new@test.com', email_change: 'requested' }),
      ),
    );

    const wrapper = wrapperFor(queryClient);
    const { result } = renderHook(() => ({ auth: useAuth(), update: useUpdateProfile() }), { wrapper });

    result.current.update.mutate({
      first_name: currentUser.first_name,
      last_name: currentUser.last_name,
      email: 'new@test.com',
      phone: currentUser.phone,
    });

    await waitFor(() => {
      expect(result.current.auth.pendingEmail).toBe('new@test.com');
    });
    expect(result.current.auth.user?.email).toBe('ana@test.com');

    const { toast } = await import('sonner');
    expect(toast.success).toHaveBeenCalledWith(
      'Enviamos un enlace de confirmación al email actual. El cambio se aplica al confirmarlo.',
    );
  });

  // `queryClient.clear()` alone would leave the `useAuth` still mounted on the
  // way to /login with no data — so it would immediately ask `GET /auth/me`
  // again, and on a shared device the answer could put the person back. The
  // seeded `null` is what settles the session as "signed out" instead.
  it('is left signed out by a logout, and does not re-read itself afterwards', async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false, staleTime: 5 * 60 * 1000 }, mutations: { retry: false } },
    });
    setSessionUser(queryClient, makeUser({ id: 'u-1', first_name: 'Ana' }));

    const { result } = renderHook(() => ({ auth: useAuth(), logout: useLogout() }), {
      wrapper: wrapperFor(queryClient),
    });
    expect(result.current.auth.user?.first_name).toBe('Ana');

    result.current.logout.mutate();

    await waitFor(() => {
      expect(result.current.auth.isAuthenticated).toBe(false);
    });
    expect(queryClient.getQueryData(queryKeys.auth.me)).toEqual({ user: null, pendingEmail: null });
    expect(mockSentrySetUser).toHaveBeenLastCalledWith(null);

    // The default MSW handler for GET /auth/me answers with a user. Nothing
    // may bring it back on its own.
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(result.current.auth.user).toBeNull();
  });
});
