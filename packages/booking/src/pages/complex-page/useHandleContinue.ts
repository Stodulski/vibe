import { useRef } from 'react';
import { HTTPError } from 'ky';
import { toast } from 'sonner';
import { useQueryClient } from '@tanstack/react-query';
import type { SelectedSlot } from '../../components/CourtSelector';
import type { BookingSlotInfo } from '../../components/BookingForm';
import type { DurationMinutes, PublicComplex, PublicHoldRequest } from '../../api/types';
import { publicComplexPath } from '../../lib/publicPaths';
import { navigateTo } from '../../lib/navigation';
import { readConfirmDraft, saveConfirmDraft } from '../../lib/handoff';
import { getProblem } from '../../lib/ApiError';
import { holdRefusalCopy } from '../../lib/bookingRefusals';
import { BOOKING_MESSAGES } from '../../messages';
import { useTakeHold } from '../../hooks/useTakeHold';
import { usePendingUntilLeave } from '../../hooks/usePendingUntilLeave';
import { useParkedUntilSolved } from '../../hooks/useParkedUntilSolved';
import { clientHoldDeadline } from '../book-confirm-page/holdTime';
import { buildConfirmState } from './buildConfirmState';
import type { HoldChallenge } from './useHoldChallenge';

const t = BOOKING_MESSAGES;

// One toast per kind: a second tap that meets the same answer replaces the
// toast on screen instead of stacking an identical one under it.
const REFUSAL_TOAST = { id: 'hold-refusal' };
const CHALLENGE_TOAST = { id: 'hold-challenge' };

// How long a refused slot keeps its answer: a second tap on it inside this
// window is the same intent, so the refusal stays on screen and nothing is
// sent. Past it, a tap is a deliberate retry and goes to the server again.
const REPEAT_TAP_WINDOW_MS = 3000;

/** The slot a hold asks for, as one comparable key. */
function slotKey(slotInfo: BookingSlotInfo): string {
  return [slotInfo.courtId, slotInfo.date, slotInfo.startTime, slotInfo.durationMinutes].join('|');
}

/**
 * The last refusal the server gave for a slot, so a quick second tap on the
 * same slot shows it again instead of sending another hold. That second hold
 * met the rate limit, or waited for a fresh challenge token, and its answer
 * replaced the real reason on screen. Only a 4xx is remembered: it will not
 * change in seconds, while a 5xx or a dropped connection may.
 */
function useRecentRefusal() {
  const last = useRef<{ key: string; at: number; message: string } | null>(null);
  return {
    remember(key: string, error: unknown, message: string) {
      const refused = error instanceof HTTPError && error.response.status < 500;
      last.current = refused ? { key, at: Date.now(), message } : null;
    },
    /** Shows the refusal again and reports true when `key` was refused a moment ago. */
    repeat(key: string): boolean {
      const refusal = last.current;
      if (refusal?.key !== key || Date.now() - refusal.at >= REPEAT_TAP_WINDOW_MS) return false;
      toast.error(refusal.message, REFUSAL_TOAST);
      return true;
    },
  };
}

/** The body of `POST /book/holds`, with the token and the previous hold when there are any. */
function holdRequest(slotInfo: BookingSlotInfo, token?: string, previous?: string): PublicHoldRequest {
  return {
    complex_id: slotInfo.complexId,
    court_id: slotInfo.courtId,
    date: slotInfo.date,
    start_time: slotInfo.startTime,
    duration_minutes: slotInfo.durationMinutes as DurationMinutes,
    ...(token ? { turnstile_token: token } : {}),
    ...(previous ? { replaces: previous } : {}),
  };
}

/**
 * Holds the slot, then off to the confirm page with it.
 *
 * The selection can be handed in directly. Choosing a court continues in the
 * same tap, and at that moment the page's `selectedSlot` is still the previous
 * render's value — reading it here would navigate with nothing. With no
 * argument, the settled selection is used.
 *
 * The hold is taken here, before the confirm page, so nobody else can book the
 * slot while this visitor types their details. It carries the Turnstile token
 * of the page's invisible widget (the one challenge of the flow) and the
 * previous hold of this tab, which the server releases first. A court picked
 * before the widget has a token waits for it instead of asking for another
 * tap; `pending` covers that wait, the hold and the move to the next page.
 * A second hold would spend a token and take a second slot, so the lock stays
 * until a failure, or until the browser shows the page again from its
 * back/forward cache: the visitor came back from confirm, which gave that hold
 * back. The selection and the hold travel as a draft in sessionStorage, keyed by
 * slug, because the confirm page is a separate document.
 */
export function useHandleContinue(
  slug: string | undefined,
  complex: PublicComplex | undefined,
  mpConnected: boolean,
  selectedSlot: SelectedSlot | null,
  dateStr: string,
  challenge: HoldChallenge,
) {
  const takeHold = useTakeHold();
  const queryClient = useQueryClient();
  const inFlight = usePendingUntilLeave();
  const recentRefusal = useRecentRefusal();

  function takeHoldAndContinue(selection: SelectedSlot) {
    if (!complex || !inFlight.start('send')) return;
    const pageSlug = String(slug);
    const slotInfo = buildConfirmState(complex, selection, dateStr);
    const previous = readConfirmDraft(pageSlug)?.holdToken;

    takeHold.mutate(holdRequest(slotInfo, challenge.token, previous), {
      onSuccess: (hold) => {
        saveConfirmDraft(pageSlug, {
          ...slotInfo,
          holdToken: hold.token,
          holdExpiresAt: clientHoldDeadline(hold.expiresAt),
        });
        navigateTo(`${publicComplexPath(pageSlug)}/book/confirm`);
      },
      onError: (error) => {
        inFlight.stop();
        const message = holdRefusalCopy(error);
        recentRefusal.remember(slotKey(slotInfo), error, message);
        toast.error(message, REFUSAL_TOAST);
        // Somebody else has the slot: the grid on screen is out of date.
        if (error instanceof HTTPError && getProblem(error)?.kind === 'slot-unavailable') {
          void queryClient.invalidateQueries({ queryKey: ['availability', pageSlug] });
        }
      },
      onSettled: () => {
        // A Turnstile token is single use: the server spent it on this hold.
        challenge.reset();
      },
    });
  }

  const { park, parked } = useParkedUntilSolved<SelectedSlot>(challenge, takeHoldAndContinue);

  function handleContinue(selection: SelectedSlot | null = selectedSlot) {
    if (!complex || !selection || !mpConnected || inFlight.isHeld()) return;
    if (recentRefusal.repeat(slotKey(buildConfirmState(complex, selection, dateStr)))) return;
    if (challenge.required && !challenge.token) {
      park(selection);
      toast.info(t.publicBooking.holdChallengePending, CHALLENGE_TOAST);
      return;
    }
    takeHoldAndContinue(selection);
  }

  return { handleContinue, pending: parked || inFlight.pending !== null };
}
