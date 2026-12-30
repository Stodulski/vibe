import { useCallback, useEffect, useRef, useState } from 'react';
import { toast } from 'sonner';
import { BOOKING_MESSAGES } from '../messages';
import type { HoldChallenge } from '../pages/complex-page/useHoldChallenge';

/** A blocked or silent widget fires no callback: past this, the visitor gets the page back. */
const CHALLENGE_WAIT_MS = 20_000;

function reportUnsolved() {
  toast.error(BOOKING_MESSAGES.publicBooking.turnstileChallengeError, { id: 'challenge-unsolved' });
}

/**
 * Work that needs the Turnstile token before the widget has one: it waits and
 * runs by itself when the token arrives. It is dropped when the challenge errors
 * or expires meanwhile, or has not answered in `CHALLENGE_WAIT_MS`, so nothing
 * is left spinning or sent much later, and the visitor is told to tap again.
 */
export function useParkedUntilSolved<T>(challenge: HoldChallenge, run: (data: T, token: string) => void) {
  const waiting = useRef<{ data: T; failures: number } | null>(null);
  const [parked, setParked] = useState(false);
  const latest = useRef(run);
  useEffect(() => {
    latest.current = run;
  });
  const { token } = challenge;
  const failures = challenge.failures ?? 0;

  useEffect(() => {
    const held = waiting.current;
    if (!held || (!token && held.failures === failures)) return;
    waiting.current = null;
    setParked(false);
    if (held.failures === failures && token) latest.current(held.data, token);
    else reportUnsolved();
  }, [token, failures]);

  useEffect(() => {
    if (!parked) return;
    const timer = setTimeout(() => {
      waiting.current = null;
      setParked(false);
      reportUnsolved();
    }, CHALLENGE_WAIT_MS);
    return () => {
      clearTimeout(timer);
    };
  }, [parked]);

  const park = useCallback(
    (data: T) => {
      waiting.current = { data, failures };
      setParked(true);
    },
    [failures],
  );

  return { park, parked };
}
