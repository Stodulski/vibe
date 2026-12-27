import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { authApi } from '../api/auth.api';
import { useStore } from '@/shared/stores';
import { queryKeys } from '@/shared/lib/queryKeys';
import { useAuthSuccessHandler } from './authSuccess';

export function useVerifyEmail() {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const logout = useStore((s) => s.logout);
  const handleAuthSuccess = useAuthSuccessHandler();
  const token = searchParams.get('token');
  const [countdown, setCountdown] = useState(3);

  const query = useQuery({
    // The token is part of the key so the query cache — not a `cancelled`
    // ref — is what dedupes the call: React StrictMode mounts this hook
    // twice in development, and without that dedup the second mount fired a
    // second POST that consumed the (single-use) token again and could
    // overwrite the first request's success with "already used".
    queryKey: queryKeys.auth.verifyEmail(token ?? ''),
    queryFn: async ({ signal }) => {
      const res = await authApi.verifyEmail(token ?? '', signal);
      // A new owner's first verification signed them in: the response set
      // their cookies, and the cleanup below would end that very session.
      if (res.user && res.csrf_token) return { user: res.user, csrf_token: res.csrf_token };
      // Clear any existing session (e.g. opened from phone with a
      // different account) now that the new one is confirmed.
      authApi.logout().catch(() => {
        /* ignore — best-effort cleanup */
      });
      logout();
      return null;
    },
    enabled: !!token,
    // The token is single-use — retrying a failed attempt would consume it
    // again and could turn a real success into a false "already used" error.
    retry: false,
    // `VerifyEmailStatus` is the error UI for this page.
    throwOnError: false,
    staleTime: Infinity,
  });

  const status: 'loading' | 'success' | 'error' = !token
    ? 'error'
    : query.isError
      ? 'error'
      : query.isSuccess
        ? 'success'
        : 'loading';

  // Signed in by the link: straight into the app, no countdown to a login page.
  const session = query.data;
  useEffect(() => {
    // Only a brand-new owner is signed in here, and they have no complex yet:
    // straight to setup, not through /dashboard and its redirect.
    if (session) handleAuthSuccess(session, { from: '/onboarding' });
    // `handleAuthSuccess` is a fresh closure every render; the session is what decides.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [session]);

  // Auto-redirect to login after successful verification.
  useEffect(() => {
    if (status !== 'success' || session) return;
    if (countdown <= 0) {
      void navigate('/login', { replace: true });
      return;
    }
    const id = setTimeout(() => {
      setCountdown((c) => c - 1);
    }, 1000);
    return () => {
      clearTimeout(id);
    };
  }, [status, countdown, navigate, session]);

  return { status, countdown };
}
