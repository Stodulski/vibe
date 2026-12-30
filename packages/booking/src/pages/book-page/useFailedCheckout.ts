import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { HTTPError } from 'ky';
import { usePublicBookingApi } from '../../api/context';
import { getProblem } from '../../lib/ApiError';
import { navigateTo } from '../../lib/navigation';
import { publicComplexPath } from '../../lib/publicPaths';
import { BOOKING_MESSAGES } from '../../messages';
import { readStoredBookingInfo } from '../../lib/storedBookingInfo';
import { failedSlotPath } from './failedSlotPath';
import { usePendingUntilLeave } from '../../hooks/usePendingUntilLeave';

/** The 409 kind the checkout routes answer when the booking is paid. */
const BOOKING_PAID_KIND = 'booking-paid';
/** The 409 kind they answer while MercadoPago is still processing a payment. */
const PAYMENT_IN_PROCESS_KIND = 'payment-in-process';

function conflictKind(error: unknown): string | undefined {
  if (!(error instanceof HTTPError) || error.response.status !== 409) return undefined;
  return getProblem(error)?.kind ?? 'conflict';
}

/** A conflict the page answers on its own, so it is not reported as a failure. */
function handled(error: unknown): boolean {
  const kind = conflictKind(error);
  return kind === BOOKING_PAID_KIND || kind === PAYMENT_IN_PROCESS_KIND;
}

/**
 * What the failure page can do with the booking a rejected payment left
 * behind, through the link token MercadoPago sent back: pay again on the same
 * checkout, or give the slot back and pick another time.
 *
 * `gone` is set once the server says the booking can no longer be paid; from
 * then on only another time is offered. `inProcess` holds the server's words
 * while MercadoPago is still processing a payment: neither action can go
 * ahead until it settles. Only a booking the server calls paid (`booking-paid`)
 * goes to the booking's own page; any other refused or failed release leaves
 * `failed` set. A release that went through lands on the hours of the day the
 * failed slot was on.
 */
export function useFailedCheckout(slug: string, token: string) {
  const api = usePublicBookingApi();
  // One lock for both: paying again and giving the slot back must not cross.
  const leave = usePendingUntilLeave<'retry' | 'release'>();
  const [gone, setGone] = useState(false);
  const [inProcess, setInProcess] = useState<string | null>(null);
  const showBooking = () => {
    navigateTo(`${publicComplexPath(slug)}/book/success?token=${encodeURIComponent(token)}`);
  };
  const handledConflict = (error: unknown): boolean => {
    // A paid booking is leaving for its own page: it alone stays pending.
    if (conflictKind(error) !== BOOKING_PAID_KIND) leave.stop();
    const kind = conflictKind(error);
    if (kind === BOOKING_PAID_KIND) {
      showBooking();
      return true;
    }
    if (kind === PAYMENT_IN_PROCESS_KIND) {
      setInProcess(getProblem(error)?.detail ?? BOOKING_MESSAGES.publicBooking.paymentFailedInProcess);
      return true;
    }
    return false;
  };

  const retry = useMutation({
    mutationFn: () => api.retryCheckout(token),
    // Back here, retry asks again: the server checks with MercadoPago that it is
    // not already paid or in process before returning the same checkout.
    onSuccess: ({ initPoint }) => {
      leave.leave(initPoint);
    },
    onError: (error) => {
      if (handledConflict(error)) return;
      if (conflictKind(error)) setGone(true);
    },
  });

  const release = useMutation({
    mutationFn: () => api.releaseCheckout(token),
    onSuccess: () => {
      navigateTo(failedSlotPath(slug, readStoredBookingInfo()));
    },
    onError: (error) => {
      handledConflict(error);
    },
  });

  const stuck = release.isError && !handled(release.error);
  const failed = (retry.isError && !gone && !handled(retry.error)) || stuck;

  return {
    gone,
    inProcess,
    failed,
    busy: leave.pending !== null || retry.isPending || release.isPending,
    /** Which action is under way, for its own spinner. */
    pending: leave.pending,
    retry: () => {
      if (!leave.start('retry')) return;
      setInProcess(null);
      retry.mutate();
    },
    release: () => {
      if (!leave.start('release')) return;
      setInProcess(null);
      release.mutate();
    },
  };
}
