import { useContext, useState, type ReactNode } from 'react';
import { HTTPError } from 'ky';
import { useEvent } from '../hooks/useEvent';
import { useEventRegistration } from '../hooks/useEventRegistration';
import { usePendingUntilLeave } from '../hooks/usePendingUntilLeave';
import { spotStatusPath } from '../lib/releaseTime';
import { HeldSpotPayment, ResumePayment, UnpaidSpotNotice } from '../components/registration/ResumePayment';
import { useQueryParams } from '../lib/navigation';
import { publicComplexPath, publicEventPath } from '../lib/publicPaths';
import { PublicBookingApiContext } from '../api/context';
import {
  clearEventRegistrationToken,
  readEventRegistrationToken,
} from '../lib/eventRegistrationStorage';
import { CheckoutLayout } from '../components/CheckoutLayout';
import { SkeletonCheckout } from '../components/skeletons/SkeletonCheckout';
import { SkeletonRegistration } from '../components/skeletons/SkeletonRegistration';
import { EventCard } from '../components/events/EventCard';
import { EventSignUpForm } from '../components/events/EventSignUpForm';
import { EventSignUpSummary } from '../components/events/EventSignUpSummary';
import { eventHasStarted, isOpenForSignUp } from '../components/events/eventFormat';
import { BOOKING_MESSAGES } from '../messages';
import {
  BackToComplexButton,
  CancelledEventNotice,
  EventLoadErrorState,
  EventNotFoundState,
  FullEventNotice,
  SignUpClosedNotice,
  PaymentFailedState,
  RegistrationNotFoundState,
} from './event-page/EventPageStates';
import { RegistrationView } from './event-page/RegistrationView';

const t = BOOKING_MESSAGES;

const PAGE = 'mx-auto flex w-full max-w-md flex-col gap-6 px-4 py-8 sm:py-12';

/** The open-play checkout: the court was chosen on the complex page, so the progress starts at the data. */
const OPEN_PLAY_STEPS = [t.events.stepCourt, t.publicBooking.stepData, t.publicBooking.stepPay] as const;

/** A state that is not the sign-up keeps the page's own narrow column. */
function framed(children: ReactNode) {
  return <div className={PAGE}>{children}</div>;
}

/** The registration a returning person holds: read through the token in the URL. */
function RegistrationPage({ slug, eventId, token }: { slug: string; eventId: string; token: string }) {
  const [params] = useQueryParams();
  const underReview = params.get('status') === 'pending';
  const { data, isLoading, isError, isFetching, timedOut, linkNotFound, refetch } = useEventRegistration(token);
  const eventPath = publicEventPath(slug, eventId);

  if (linkNotFound) return <RegistrationNotFoundState slug={slug} eventPath={eventPath} />;
  if (isLoading) return <SkeletonRegistration />;
  if (isError || !data) {
    return (
      <EventLoadErrorState
        onRetry={() => {
          void refetch();
        }}
      />
    );
  }
  return (
    <RegistrationView
      slug={slug}
      token={token}
      eventPath={eventPath}
      registration={data}
      underReview={underReview}
      timedOut={timedOut}
      payment={
        <HeldSpotPayment kind="event" token={token} pagePath={eventPath} timedOut={timedOut} heldUntil={data.held_until} />
      }
      refreshing={isFetching}
      onRefresh={() => {
        void refetch();
      }}
    />
  );
}

/** Starting over after a failed payment: the held spot is released, then the form comes back. */
function usePaymentRetry(slug: string, eventId: string, onDone: () => void) {
  const api = useContext(PublicBookingApiContext);
  const lock = usePendingUntilLeave();
  async function retry() {
    if (!lock.start('send')) return;
    const token = readEventRegistrationToken(eventId);
    try {
      if (token && api) {
        // Paid meanwhile in another tab: cancelling would give up a paid spot.
        const spot = await api.getEventRegistration(token);
        if (spot.status === 'confirmed') {
          lock.leave(spotStatusPath(publicEventPath(slug, eventId), token));
          return;
        }
        await api.cancelEventRegistration({ token });
      }
    } catch {
      // Already released or never held: the form is offered either way.
    }
    clearEventRegistrationToken(eventId);
    lock.stop();
    onDone();
  }
  return { pending: lock.pending !== null, retry };
}

function EventSignUpPage({ slug, eventId, paymentFailed }: { slug: string; eventId: string; paymentFailed: boolean }) {
  const [, setParams] = useQueryParams();
  const [showFailure, setShowFailure] = useState(paymentFailed);
  // Read once: a spot taken from this page is on its way to its checkout.
  const [unpaidToken] = useState(() => readEventRegistrationToken(eventId));
  const pagePath = publicEventPath(slug, eventId);
  const { data: event, isLoading, error, refetch } = useEvent(slug, eventId);
  const { pending, retry } = usePaymentRetry(slug, eventId, () => {
    setShowFailure(false);
    setParams(new URLSearchParams());
  });

  if (isLoading) return <SkeletonCheckout variant="signup" />;
  if (error instanceof HTTPError && error.response.status === 404) return framed(<EventNotFoundState slug={slug} />);
  if (error || !event) {
    return framed(
      <EventLoadErrorState
        onRetry={() => {
          void refetch();
        }}
      />,
    );
  }

  const resume = unpaidToken && <ResumePayment kind="event" token={unpaidToken} pagePath={pagePath} />;
  if (showFailure) return framed(<PaymentFailedState onRetry={() => void retry()} isRetrying={pending} resume={resume} />);

  const started = eventHasStarted(event);
  const cancelled = event.status === 'cancelled';
  const open = isOpenForSignUp(event) && !started;
  if (open) {
    // The way back goes to the complex. No "Ver el complejo": this page is the checkout.
    return (
      <CheckoutLayout
        currentStep={2}
        steps={OPEN_PLAY_STEPS}
        back={{ label: t.events.back, href: publicComplexPath(slug) }}
        summary={<EventSignUpSummary event={event} />}
      >
        {unpaidToken && <UnpaidSpotNotice kind="event" token={unpaidToken} pagePath={pagePath} />}
        <EventSignUpForm slug={slug} event={event} />
      </CheckoutLayout>
    );
  }
  return framed(
    // The fade sits on the content, not on the page column, so no skeleton fades.
    <div className="animate-fade-in flex flex-col gap-6">
      <EventCard event={event} headingLevel="h1" />
      {cancelled && <CancelledEventNotice />}
      {!cancelled && started && <SignUpClosedNotice />}
      {!cancelled && !started && <FullEventNotice />}
      <BackToComplexButton slug={slug} />
    </div>,
  );
}

/**
 * `/c/<slug>/events/<id>`: the event, its sign-up form and, when the checkout
 * returns here (`?token=...&registered=1`, `&status=pending`, or
 * `?error=payment_failed`), what became of the payment.
 */
export default function EventPage({ slug, eventId }: { slug: string; eventId: string }) {
  const [params] = useQueryParams();
  const token = params.get('token');
  const paymentFailed = params.get('error') === 'payment_failed';

  if (token) {
    return (
      <div className={PAGE}>
        <RegistrationPage slug={slug} eventId={eventId} token={token} />
      </div>
    );
  }
  return <EventSignUpPage slug={slug} eventId={eventId} paymentFailed={paymentFailed} />;
}
