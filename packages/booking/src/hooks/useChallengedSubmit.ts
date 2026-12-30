import { useCallback, useEffect, useRef } from 'react';
import { toast } from 'sonner';
import { BOOKING_MESSAGES } from '../messages';
import type { HoldChallenge } from '../pages/complex-page/useHoldChallenge';
import { useParkedUntilSolved } from './useParkedUntilSolved';

/**
 * Sends a form with the Turnstile token of its invisible widget, the way the
 * complex page takes a hold: a submit before the challenge has a token is
 * parked, the visitor is told the check is finishing, and it goes out by itself
 * as soon as the token arrives. With no site key the form is sent at once,
 * without a token. The caller resets the challenge when the request settles: a
 * token is single use. `waiting` is true while a submit is parked.
 */
export function useChallengedSubmit<T>(
  challenge: HoldChallenge,
  send: (data: T, token: string | undefined) => void,
): { submit: (data: T) => void; waiting: boolean } {
  const latest = useRef(send);
  useEffect(() => {
    latest.current = send;
  });
  const { park, parked } = useParkedUntilSolved<T>(challenge, send);
  const { token, required } = challenge;
  const submit = useCallback(
    (data: T) => {
      if (required && !token) {
        park(data);
        toast.info(BOOKING_MESSAGES.publicBooking.holdChallengePending);
        return;
      }
      latest.current(data, token);
    },
    [required, token, park],
  );
  return { submit, waiting: parked };
}
