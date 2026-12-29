import type { ReactNode } from 'react';
import { AlertTriangle, CalendarX, Clock, Info, Lock, XCircle } from 'lucide-react';
import { Button, LoadingButton, LoadingSpinner, StatusHero } from '@vibe/ui';
import { BOOKING_MESSAGES } from '../../messages';
import { releaseTime } from '../../lib/releaseTime';
import { publicComplexPath } from '../../lib/publicPaths';

const t = BOOKING_MESSAGES;

export function BackToComplexButton({ slug }: { slug: string }) {
  return (
    <Button asChild variant="outline" className="min-h-12">
      <a href={publicComplexPath(slug)}>{t.events.backToComplex}</a>
    </Button>
  );
}

export function EventNotFoundState({ slug }: { slug: string }) {
  return (
    <StatusHero
      icon={CalendarX}
      tone="neutral"
      size="large"
      title={t.events.eventNotFound}
      description={t.events.eventNotFoundDescription}
    >
      <BackToComplexButton slug={slug} />
    </StatusHero>
  );
}

export function EventLoadErrorState({ onRetry }: { onRetry: () => void }) {
  return (
    <StatusHero
      icon={AlertTriangle}
      tone="warning"
      size="large"
      title={t.events.eventLoadError}
      description={t.publicBooking.complexLoadErrorDescription}
    >
      <Button variant="outline" className="min-h-12" onClick={onRetry}>
        {t.publicBooking.tryAgain}
      </Button>
    </StatusHero>
  );
}

export function RegistrationNotFoundState({ slug, eventPath }: { slug: string; eventPath: string }) {
  return (
    <StatusHero
      icon={XCircle}
      tone="neutral"
      size="large"
      title={t.events.registrationNotFoundTitle}
      description={t.events.registrationNotFoundDescription}
    >
      <div className="flex flex-col gap-2">
        <Button asChild className="min-h-12">
          <a href={eventPath}>{t.events.signUp}</a>
        </Button>
        <BackToComplexButton slug={slug} />
      </div>
    </StatusHero>
  );
}

/**
 * A spot still held. The status does not tell "not paid yet" from "payment in
 * process", so `payment` is the way back to the checkout only when the page
 * decided to offer it (`HeldSpotPayment`).
 */
export function ProcessingState({
  heldUntil,
  underReview,
  timedOut,
  refreshing,
  onRefresh,
  payment,
}: {
  heldUntil: string | undefined;
  underReview: boolean;
  timedOut: boolean;
  refreshing: boolean;
  onRefresh: () => void;
  payment?: ReactNode;
}) {
  const releasedAt = underReview ? null : releaseTime(heldUntil);
  return (
    <StatusHero
      icon={Clock}
      tone={underReview ? 'info' : 'neutral'}
      size="large"
      title={underReview ? t.events.underReviewTitle : t.events.processingTitle}
      description={underReview ? t.events.underReviewDescription : t.events.processingDescription}
    >
      {releasedAt && <p className="text-text-secondary text-sm">{t.events.unpaidRelease(releasedAt)}</p>}
      {timedOut ? (
        <LoadingButton variant="outline" className="min-h-12" loading={refreshing} onClick={onRefresh}>
          {t.events.refreshStatus}
        </LoadingButton>
      ) : (
        // The status is being polled: show that the page is still looking.
        <LoadingSpinner />
      )}
      {payment}
    </StatusHero>
  );
}

export function ExpiredState({ eventPath, slug }: { eventPath: string; slug: string }) {
  return (
    <StatusHero
      icon={Clock}
      tone="warning"
      size="large"
      title={t.events.expiredTitle}
      description={t.events.expiredDescription}
    >
      <div className="flex flex-col gap-2">
        <Button asChild className="min-h-12">
          <a href={eventPath}>{t.events.expiredAction}</a>
        </Button>
        <BackToComplexButton slug={slug} />
      </div>
    </StatusHero>
  );
}

/** `resume` is the way back to the held spot's own checkout; without it the page only starts over. */
export function PaymentFailedState({
  onRetry,
  isRetrying,
  resume,
}: {
  onRetry: () => void;
  isRetrying: boolean;
  resume?: ReactNode;
}) {
  return (
    <StatusHero
      icon={XCircle}
      tone="error"
      size="large"
      title={t.publicBooking.paymentFailed}
      description={resume ? t.events.paymentFailedHeldDescription : t.events.paymentFailedDescription}
    >
      <div className="flex flex-col gap-2">
        {resume}
        <LoadingButton
          variant={resume ? 'outline' : 'default'}
          className="min-h-12"
          onClick={onRetry}
          loading={isRetrying}
        >
          {resume ? t.events.paymentFailedStartOver : t.events.paymentFailedAction}
        </LoadingButton>
      </div>
    </StatusHero>
  );
}

export function CancelledEventNotice() {
  return (
    <StatusHero
      icon={CalendarX}
      tone="warning"
      size="large"
      title={t.events.cancelledTitle}
      description={t.events.cancelledDescription}
    />
  );
}

export function FullEventNotice() {
  return (
    <p role="status" className="text-text-secondary text-sm">
      <Info className="mr-1 inline size-4 align-text-bottom" aria-hidden="true" />
      {t.events.fullDescription}
    </p>
  );
}

export function SignUpClosedNotice() {
  return (
    <p role="status" className="text-text-secondary text-sm">
      <Lock className="mr-1 inline size-4 align-text-bottom" aria-hidden="true" />
      {t.events.signUpClosed}
    </p>
  );
}
