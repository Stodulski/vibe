import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { LoadingButton } from '@vibe/ui';
import { usePublicBookingApi } from '../../api/context';
import { useUnpaidSpot, type SpotKind } from '../../hooks/useUnpaidSpot';
import { useQueryParams } from '../../lib/navigation';
import { queryKeys } from '../../lib/queryKeys';
import { releaseTime } from '../../lib/releaseTime';
import { BOOKING_MESSAGES } from '../../messages';

const t = BOOKING_MESSAGES.events;

/**
 * How long a returning person waits before the payment is offered again. One
 * who just paid is confirmed within it, and MercadoPago's own search may not
 * show a payment made seconds ago.
 */
const OFFER_AFTER_MS = 10_000;

interface SpotProps {
  kind: SpotKind;
  token: string;
  /** The page of the event or tournament the spot is in. */
  pagePath: string;
}

/**
 * The action that goes back to a held spot's checkout, with what the server
 * answered when it cannot. `onReleased` adds the other way out: letting the spot
 * go, to sign up again with other data.
 */
export function ResumePayment({ kind, token, pagePath, onReleased }: SpotProps & { onReleased?: () => void }) {
  const { gone, message, pending, resume, release } = useUnpaidSpot(kind, token, pagePath, onReleased);
  return (
    <>
      {message && (
        <p role="alert" className="text-text-secondary text-sm">
          {message}
        </p>
      )}
      {!gone && (
        <LoadingButton className="min-h-12" loading={pending === 'resume'} disabled={pending !== null} onClick={resume}>
          {t.resumePayment}
        </LoadingButton>
      )}
      {onReleased && (
        <LoadingButton
          variant={gone ? 'default' : 'outline'}
          className="min-h-12"
          loading={pending === 'release'}
          disabled={pending !== null}
          onClick={release}
        >
          {t.paymentFailedStartOver}
        </LoadingButton>
      )}
    </>
  );
}

/**
 * `ResumePayment` on the page the checkout returns to. Never while MercadoPago
 * says it took or is reviewing a payment, unless an approved one is still
 * unconfirmed once the page stopped polling: the server then asks MercadoPago.
 */
export function HeldSpotPayment({
  heldUntil,
  timedOut,
  ...spot
}: SpotProps & { heldUntil: string | undefined; timedOut: boolean }) {
  const [params] = useQueryParams();
  const [waited, setWaited] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => {
      setWaited(true);
    }, OFFER_AFTER_MS);
    return () => {
      clearTimeout(timer);
    };
  }, []);

  const statuses = [...params.getAll('status'), ...params.getAll('collection_status')];
  const underReview = statuses.some((status) => status === 'pending' || status === 'in_process');
  const approved = statuses.includes('approved');
  if (underReview || (approved ? !timedOut : !waited) || !releaseTime(heldUntil)) return null;
  return <ResumePayment {...spot} />;
}

/** On the sign-up page: this browser holds a spot nobody paid, and can still pay it. */
export function UnpaidSpotNotice({ kind, token, pagePath }: SpotProps) {
  const api = usePublicBookingApi();
  const { data } = useQuery({
    queryKey:
      kind === 'event' ? queryKeys.eventRegistration.byToken(token) : queryKeys.tournamentRegistration.byToken(token),
    queryFn: async ({ signal }) =>
      kind === 'event' ? api.getEventRegistration(token, signal) : api.getTournamentRegistration(token, signal),
    // An unread spot shows no notice: the sign-up below still works.
    throwOnError: false,
    retry: false,
  });
  const until = data?.status === 'held' ? releaseTime(data.held_until) : null;
  if (!until) return null;
  return (
    <section
      aria-label={t.unpaidSpotTitle}
      className="border-border-subtle bg-bg-subtle flex flex-col gap-3 rounded-2xl border p-4"
    >
      <div>
        <p className="text-text-primary text-base font-semibold">{t.unpaidSpotTitle}</p>
        <p className="text-text-secondary text-sm">{t.unpaidSpotUntil(until)}</p>
      </div>
      <ResumePayment kind={kind} token={token} pagePath={pagePath} />
    </section>
  );
}
