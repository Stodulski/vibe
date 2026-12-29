import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { HTTPError } from 'ky';
import { usePublicBookingApi } from '../api/context';
import { getProblem } from '../lib/ApiError';
import { navigateTo } from '../lib/navigation';
import { spotStatusPath } from '../lib/releaseTime';
import { BOOKING_MESSAGES } from '../messages';
import { usePendingUntilLeave, useSpotStatusOnReturn } from './usePendingUntilLeave';

export type SpotKind = 'event' | 'tournament';

const t = BOOKING_MESSAGES.events;

/**
 * Goes back to the checkout of a held spot nobody paid. The server hands back
 * the same checkout, after asking MercadoPago that nothing was paid on it.
 *
 * `gone` is set once the spot can no longer be paid. A spot that turns out to be
 * paid goes to its own page. `message` is what to tell the person otherwise.
 */
export function useResumePayment(kind: SpotKind, token: string, pagePath: string) {
  const api = usePublicBookingApi();
  const lock = usePendingUntilLeave();
  const openStatusOnReturn = useSpotStatusOnReturn(pagePath);
  const [gone, setGone] = useState(false);
  const [message, setMessage] = useState<string | null>(null);

  const { mutate } = useMutation({
    mutationFn: () => (kind === 'event' ? api.resumeEventCheckout(token) : api.resumeTournamentCheckout(token)),
    onSuccess: ({ initPoint }) => {
      openStatusOnReturn(token);
      lock.leave(initPoint);
    },
    onError: (error) => {
      const refused = error instanceof HTTPError && (error.response.status === 409 || error.response.status === 404);
      const problem = refused ? getProblem(error) : undefined;
      if (problem?.kind === 'booking-paid') {
        navigateTo(spotStatusPath(pagePath, token));
        return;
      }
      lock.stop();
      if (problem?.kind === 'payment-in-process') setMessage(t.resumeInProcess);
      else if (refused) {
        setGone(true);
        setMessage(t.resumeGone);
      } else setMessage(t.resumeError);
    },
  });

  return {
    gone,
    message,
    pending: lock.pending !== null,
    resume: () => {
      if (!lock.start('send')) return;
      setMessage(null);
      mutate();
    },
  };
}
