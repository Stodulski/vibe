import { describe, it, expect, vi } from 'vitest';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { act, renderHook, waitFor } from '@testing-library/react';
import { useLogout } from './useLogout';
import { authApi } from '../api/auth.api';

vi.mock('../api/auth.api', () => ({ authApi: { logout: vi.fn() } }));
vi.mock('sonner', () => ({ toast: { loading: vi.fn(), dismiss: vi.fn() } }));

describe('useLogout', () => {
  it('sends one request however many menus ask while it is in flight', async () => {
    let answer: () => void = () => undefined;
    vi.mocked(authApi.logout).mockReturnValue(
      new Promise((resolve) => {
        answer = () => {
          resolve(undefined);
        };
      }),
    );
    const queryClient = new QueryClient();
    // Two instances: the sidebar and the mobile sheet each call the hook.
    const { result } = renderHook(() => [useLogout(), useLogout()] as const, {
      wrapper: ({ children }) => (
        <QueryClientProvider client={queryClient}>
          <MemoryRouter>{children}</MemoryRouter>
        </QueryClientProvider>
      ),
    });

    act(() => {
      result.current[0].mutate();
      result.current[0].mutate();
      result.current[1].mutate();
    });

    await waitFor(() => {
      expect(result.current[1].isPending).toBe(true);
    });
    expect(authApi.logout).toHaveBeenCalledTimes(1);

    act(() => {
      answer();
    });
    await waitFor(() => {
      expect(result.current[1].isPending).toBe(false);
    });
  });
});
