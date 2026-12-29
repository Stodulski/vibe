import { useMutation } from '@tanstack/react-query';
import { toast } from 'sonner';
import { authApi } from '../api/auth.api';
import { getHttpStatus } from '@/shared/lib/utils';
import { getTurnstileError } from '@/shared/lib/serverErrors';
import { ES_AR } from '@/shared/i18n/es_AR';

const t = ES_AR;

interface ForgotPasswordVariables {
  email: string;
  turnstile_token?: string;
}

interface UseForgotPasswordOptions {
  /** Called on every failed submit — Turnstile tokens are single-use, so the widget must reset before the next attempt. */
  resetTurnstile?: () => void;
}

export function useForgotPassword(options?: UseForgotPasswordOptions) {
  const mutation = useMutation({
    // `turnstile_token` is passed as a second positional argument only when
    // present — always passing it (even as `undefined`) would change the
    // recorded call shape from `forgotPassword(email)` to
    // `forgotPassword(email, undefined)`, which callers asserting the call
    // via `toHaveBeenCalledWith(email)` would no longer match.
    mutationFn: ({ email, turnstile_token }: ForgotPasswordVariables) =>
      turnstile_token ? authApi.forgotPassword(email, turnstile_token) : authApi.forgotPassword(email),
    onError: (error: unknown) => {
      options?.resetTurnstile?.();

      const turnstileError = getTurnstileError(error);
      if (turnstileError) {
        toast.error(turnstileError);
        return;
      }

      const status = getHttpStatus(error);
      if (status === 429) {
        toast.error(t.auth.rateLimitError);
      } else if (status === undefined) {
        // Nothing answered, so nothing was sent, and saying so reveals no account.
        toast.error(t.common.networkError);
      }
      // Any other HTTP answer still reads as "sent" below — never confirm
      // whether an email address is registered (email enumeration).
    },
  });

  const turnstileError = mutation.isError ? getTurnstileError(mutation.error) : undefined;
  const status = getHttpStatus(mutation.error);

  return {
    mutate: mutation.mutate,
    isPending: mutation.isPending,
    // A rate limit, a failed Turnstile challenge or no answer at all are the
    // failures worth surfacing; every other HTTP answer, success included,
    // reads as "sent" (never confirm whether an email address is
    // registered — email enumeration).
    sent: mutation.isSuccess || (mutation.isError && ![undefined, 429].includes(status) && !turnstileError),
  };
}
