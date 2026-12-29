import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { HTTPError } from 'ky';
import { usePublicBookingApi } from '../api/context';
import { getProblem } from '../lib/ApiError';
import { spotStatusPath } from '../lib/releaseTime';
import { BOOKING_MESSAGES } from '../messages';
import { usePendingUntilLeave, useSpotStatusOnReturn } from './usePendingUntilLeave';

export type SpotKind = 'event' | 'tournament';

const t = BOOKING_MESSAGES.events;

function isRefusal(error: unknown, statuses: number[]): boolean {
  return error instanceof HTTPError && statuses.includes(error.response.status);
}

/** The same three calls for either kind of sign-up. */
function spotApi(api: ReturnType<typeof usePublicBookingApi>, kind: SpotKind) {
  return kind === 'event'
    ? { read: api.getEventRegistration, resume: api.resumeEventCheckout, cancel: api.cancelEventRegistration }
    : {
        read: api.getTournamentRegistration,
        resume: api.resumeTournamentCheckout,
        cancel: api.cancelTournamentRegistration,
      };
}

/** Cancels a spot still held. A paid one can be cancelled too, and here nobody asked for that. */
async function letGo(spot: ReturnType<typeof spotApi>, token: string): Promise<'paid' | 'released'> {
  const { status } = await spot.read(token);
  if (status === 'confirmed') return 'paid';
  if (status === 'held') await spot.cancel({ token });
  return 'released';
}

/**
 * What a person can do with a held spot nobody paid: go back to its checkout,
 * or let it go to sign up again. The server asks MercadoPago first in both.
 *
 * `gone` is set once the spot can no longer be paid. A spot that turns out to be
 * paid goes to its own page. `message` is what to tell the person otherwise.
 */
export function useUnpaidSpot(kind: SpotKind, token: string, pagePath: string, onReleased?: () => void) {
  const api = usePublicBookingApi();
  // One lock for both: paying the spot and letting it go must not cross.
  const lock = usePendingUntilLeave<'resume' | 'release'>();
  const openStatusOnReturn = useSpotStatusOnReturn(pagePath);
  const [gone, setGone] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const showSpot = () => {
    lock.leave(spotStatusPath(pagePath, token));
  };

  /** Answers a paid spot and one in process alike for both; false for any other error. */
  const settled = (error: unknown): boolean => {
    const problem = error instanceof HTTPError && error.response.status === 409 ? getProblem(error)?.kind : undefined;
    if (problem === 'booking-paid') {
      showSpot();
      return true;
    }
    lock.stop();
    if (problem !== 'payment-in-process') return false;
    setMessage(t.resumeInProcess);
    return true;
  };

  const resume = useMutation({
    mutationFn: () => spotApi(api, kind).resume(token),
    onSuccess: ({ initPoint }) => {
      openStatusOnReturn(token);
      lock.leave(initPoint);
    },
    onError: (error) => {
      if (settled(error)) return;
      const over = isRefusal(error, [404, 409]);
      setGone(over);
      setMessage(over ? t.resumeGone : t.resumeError);
    },
  });

  const release = useMutation({
    mutationFn: () => letGo(spotApi(api, kind), token),
    onSuccess: (outcome) => {
      if (outcome === 'paid') {
        showSpot();
        return;
      }
      lock.stop();
      onReleased?.();
    },
    onError: (error) => {
      if (settled(error)) return;
      // Already over: there is nothing left to let go.
      if (isRefusal(error, [400, 404, 410])) onReleased?.();
      else setMessage(t.releaseError);
    },
  });

  const run = (key: 'resume' | 'release', mutate: () => void) => () => {
    if (!lock.start(key)) return;
    setMessage(null);
    mutate();
  };
  const actions = { resume: run('resume', resume.mutate), release: run('release', release.mutate) };
  return { gone, message, pending: lock.pending, ...actions };
}
