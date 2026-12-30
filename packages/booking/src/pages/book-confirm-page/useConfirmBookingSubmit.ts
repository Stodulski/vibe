import { useState } from 'react';
import { usePublicBooking } from '../../hooks/usePublicBooking';
import { usePendingUntilLeave, useReturnFromCheckout } from '../../hooks/usePendingUntilLeave';
import { BOOKING_INFO_KEY } from '../../lib/storedBookingInfo';
import type { PublicBookingFormData } from '../../schemas/public-booking.schema';
import { buildBookingRequest } from './buildBookingRequest';
import { buildBookingInfo } from './buildBookingInfo';
import { safeSessionStorage } from '@vibe/ui';
import { publicComplexPath } from '../../lib/publicPaths';
import { navigateTo } from '../../lib/navigation';
import { clearBookingResult, clearConfirmDraft, saveBookingResult, type ConfirmDraft } from '../../lib/handoff';

/** What the submit tells the page's hold about. See `useSlotHold`. */
export interface ConfirmHoldEvents {
  /** The server says the hold is gone: back to the hours with the expired notice. */
  onExpired: () => void;
  /** The booking converted the hold; leaving the page now must keep it. */
  onConverted: () => void;
  /** A submit started (`true`) or failed (`false`): while one runs, a reclaim's answer is ignored. */
  onSubmitting: (active: boolean) => void;
}

/**
 * MercadoPago sends the browser to the success page by itself (the back_urls,
 * backend/internal/booklink). This page shows again only when the visitor
 * returns another way, and would sit on "Abriendo Mercado Pago..." for good.
 */
function outcomePath(slug: string | undefined, checkoutToken: string | null) {
  if (checkoutToken === null) return null;
  return `${publicComplexPath(String(slug))}/book/success?token=${encodeURIComponent(checkoutToken)}`;
}

export function useConfirmBookingSubmit(
  slug: string | undefined,
  slotInfo: ConfirmDraft,
  hold: ConfirmHoldEvents,
) {

  // The booking's credential once the browser was sent to MercadoPago.
  const [checkoutToken, setCheckoutToken] = useState<string | null>(null);
  const redirecting = checkoutToken !== null;
  useReturnFromCheckout(outcomePath(slug, checkoutToken));
  const leave = usePendingUntilLeave();
  const [paymentLinkError, setPaymentLinkError] = useState(false);
  // Kept so "Reintentar" can resubmit exactly what the person already typed —
  // the whole point of the persistent error is that their data is not lost.
  const [lastFormData, setLastFormData] = useState<PublicBookingFormData | null>(null);

  const mutation = usePublicBooking({
    onConflict: () => {
      // Slot was taken — redirect back to slot selection with date pre-selected.
      clearConfirmDraft(String(slug));
      navigateTo(`${publicComplexPath(String(slug))}?date=${slotInfo.date}`, { replace: true });
    },
    onPaymentLinkError: () => {
      setPaymentLinkError(true);
    },
    onHoldExpired: hold.onExpired,
  });

  function handleSubmit(formData: PublicBookingFormData) {
    if (!leave.start('send')) return;
    setPaymentLinkError(false);
    setLastFormData(formData);
    hold.onSubmitting(true);
    mutation.mutate(buildBookingRequest(slotInfo, formData, slotInfo.holdToken), {
      onError: () => {
        leave.stop();
        hold.onSubmitting(false);
      },
      onSuccess: (data) => {
        hold.onConverted();
        const bookingInfo = buildBookingInfo(slotInfo, formData.client_phone);

        // Persist bookingInfo so it survives the MP redirect. Best-effort: in
        // Safari private browsing (or a full quota) the write fails silently
        // and the summary is lost, but the booking already exists on the
        // server; getting stuck on this screen with a blocked slot would be
        // worse.
        safeSessionStorage.set(BOOKING_INFO_KEY, JSON.stringify(bookingInfo));
        clearConfirmDraft(String(slug));

        if (data.mp_init_point) {
          // A result left by an earlier booking must not answer for this one
          // when MercadoPago brings the browser back.
          clearBookingResult(String(slug));
          setCheckoutToken(data.token);
          window.location.href = data.mp_init_point;
        } else {
          saveBookingResult(String(slug), { token: data.token, bookingInfo });
          navigateTo(`${publicComplexPath(String(slug))}/book/success`, { replace: true });
        }
      },
    });
  }

  function retry() {
    if (lastFormData) handleSubmit(lastFormData);
  }

  return {
    handleSubmit,
    isLoading: mutation.isPending || leave.pending !== null,
    redirecting,
    paymentLinkError,
    retry,
  };
}
