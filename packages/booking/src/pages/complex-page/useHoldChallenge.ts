import { useCallback, useState } from 'react';
import { useBookingConfig } from '../../config';

/** The Turnstile challenge of the complex page, as taking a hold sees it. */
export interface HoldChallenge {
  /** True when the storefront has a site key: no hold without a token. */
  required: boolean;
  token: string | undefined;
  /** How many times the challenge errored or expired: whatever waits for a token gives up on a change. */
  failures?: number;
  /** Throws the spent token away and asks for a fresh one. */
  reset: () => void;
}

/**
 * The state behind the invisible Turnstile widget of the complex page: its
 * token, and a generation the page uses as the widget's `key`. A token is
 * single use, so `reset` drops it and bumps the generation, which mounts a
 * fresh widget that solves a new challenge.
 */
export function useHoldChallenge() {
  const { turnstileSiteKey } = useBookingConfig();
  const [token, setToken] = useState<string>();
  const [generation, setGeneration] = useState(0);
  const [failures, setFailures] = useState(0);
  const reset = useCallback(() => {
    setToken(undefined);
    setGeneration((current) => current + 1);
  }, []);
  // The widget passes `undefined` only when it errored, timed out or expired.
  const onTokenChange = useCallback((next: string | undefined) => {
    setToken(next);
    if (next === undefined) setFailures((current) => current + 1);
  }, []);
  const challenge: HoldChallenge = { required: Boolean(turnstileSiteKey), token, failures, reset };
  return { challenge, generation, onTokenChange };
}
