import { createElement } from 'react';
import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query';
import { Loader2 } from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { toast } from 'sonner';
import { authApi } from '../api/auth.api';
import { setSessionUser } from './session';
import { ES_AR } from '@/shared/i18n/es_AR';
import { queryKeys } from '@/shared/lib/queryKeys';
import { useStore } from '@/shared/stores';

const TOAST_ID = 'logout';

export function useLogout() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const logout = useStore((s) => s.logout);
  const mutationKey = queryKeys.auth.logout;
  const isPending = useIsMutating({ mutationKey }) > 0;

  const mutation = useMutation({
    mutationKey,
    mutationFn: () => authApi.logout(),
    onSettled: () => {
      toast.dismiss(TOAST_ID);
      logout();
      queryClient.clear();
      // `clear()` empties the session query too, and the `useAuth` mounted on
      // /login would immediately go ask `GET /auth/me` who is signed in — a
      // request whose answer we already know. Seeding `null` answers it, and
      // keeps the login screen from flashing its loading spinner on the way in.
      setSessionUser(queryClient, null);
      void navigate('/login', { replace: true });
    },
  });

  const mutate = () => {
    // Asked of the cache, not of this instance: each menu that offers logout has its own.
    if (queryClient.isMutating({ mutationKey }) > 0) return;
    // Our own spinner: sonner's stops moving under reduced motion.
    toast.loading(ES_AR.auth.loggingOut, {
      id: TOAST_ID,
      icon: createElement(Loader2, { className: 'size-4 animate-spin', 'aria-hidden': true }),
    });
    mutation.mutate();
  };

  return { mutate, isPending };
}
