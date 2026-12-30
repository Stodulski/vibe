import { AlertTriangle, CalendarX, Clock, Info, Lock, XCircle } from 'lucide-react';
import { Button, LoadingButton, LoadingSpinner, StatusHero } from '@vibe/ui';
import { BOOKING_MESSAGES } from '../../messages';
import { VENUE_TIME_ZONE } from '../../lib/venueDate';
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

/** The venue's clock time the unpaid spot is released at, while that is still ahead. */
function releaseTime(heldUntil: string | undefined): string | null {
  if (!heldUntil || Date.parse(heldUntil) <= Date.now()) return null;
  return new Intl.DateTimeFormat('es-AR', {
    timeZone: VENUE_TIME_ZONE,
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(new Date(heldUntil));
}

/**
 * A spot still held. The server does not tell "not paid yet" from "payment in
 * process", so no payment is offered here: a second one could be charged.
 */
export function ProcessingState({
  heldUntil,
  underReview,
  timedOut,
  refreshing,
  onRefresh,
}: {
  heldUntil: string | undefined;
  underReview: boolean;
  timedOut: boolean;
  refreshing: boolean;
  onRefresh: () => void;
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

export function PaymentFailedState({ onRetry, isRetrying }: { onRetry: () => void; isRetrying: boolean }) {
  return (
    <StatusHero
      icon={XCircle}
      tone="error"
      size="large"
      title={t.publicBooking.paymentFailed}
      description={t.events.paymentFailedDescription}
    >
      <LoadingButton className="min-h-12" onClick={onRetry} loading={isRetrying}>
        {t.events.paymentFailedAction}
      </LoadingButton>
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
