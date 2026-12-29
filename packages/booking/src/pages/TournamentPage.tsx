import { useContext, useState } from 'react';
import { HTTPError } from 'ky';
import { useTournament } from '../hooks/useTournament';
import { useTournamentRegistration } from '../hooks/useTournamentRegistration';
import { usePendingUntilLeave } from '../hooks/usePendingUntilLeave';
import { spotStatusPath } from '../lib/releaseTime';
import { HeldSpotPayment, ResumePayment, UnpaidSpotNotice } from '../components/registration/ResumePayment';
import { useQueryParams } from '../lib/navigation';
import { publicTournamentPath } from '../lib/publicPaths';
import { PublicBookingApiContext } from '../api/context';
import {
  clearTournamentRegistrationToken,
  readTournamentRegistrationToken,
} from '../lib/tournamentRegistrationStorage';
import { SkeletonRegistration } from '../components/skeletons/SkeletonRegistration';
import { SkeletonTournament } from '../components/skeletons/SkeletonTournament';
import { CategorySection } from '../components/tournaments/CategorySection';
import { sportLabel, tournamentDates } from '../components/tournaments/tournamentModel';
import { tournamentLabel } from '../lib/traitLabels';
import { BackToComplexButton, PaymentFailedState, RegistrationNotFoundState } from './event-page/EventPageStates';
import {
  CancelledTournamentNotice,
  TournamentLoadErrorState,
  TournamentNotFoundState,
} from './tournament-page/TournamentPageStates';
import { TournamentRegistrationView } from './tournament-page/TournamentRegistrationView';

const PAGE = 'mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:py-12';
const NARROW_PAGE = 'mx-auto flex w-full max-w-md flex-col gap-6 px-4 py-8 sm:py-12';

/** The registration a returning pair holds: read through the token in the URL. */
function RegistrationPage({ slug, tournamentId, token }: { slug: string; tournamentId: string; token: string }) {
  const [params] = useQueryParams();
  const underReview = params.get('status') === 'pending';
  const { data, isLoading, isError, isFetching, timedOut, linkNotFound, refetch } = useTournamentRegistration(token);
  const tournamentPath = publicTournamentPath(slug, tournamentId);

  if (linkNotFound) return <RegistrationNotFoundState slug={slug} eventPath={tournamentPath} />;
  if (isLoading) return <SkeletonRegistration />;
  if (isError || !data) {
    return (
      <TournamentLoadErrorState
        onRetry={() => {
          void refetch();
        }}
      />
    );
  }
  return (
    <TournamentRegistrationView
      slug={slug}
      token={token}
      tournamentPath={tournamentPath}
      registration={data}
      underReview={underReview}
      timedOut={timedOut}
      payment={
        <HeldSpotPayment kind="tournament" token={token} pagePath={tournamentPath} timedOut={timedOut} heldUntil={data.held_until} />
      }
      refreshing={isFetching}
      onRefresh={() => {
        void refetch();
      }}
    />
  );
}

/** Starting over after a failed payment: the held spot is released, then the page comes back. */
function usePaymentRetry(slug: string, tournamentId: string, onDone: () => void) {
  const api = useContext(PublicBookingApiContext);
  const lock = usePendingUntilLeave();
  async function retry() {
    if (!lock.start('send')) return;
    const token = readTournamentRegistrationToken(tournamentId);
    try {
      if (token && api) {
        // Paid meanwhile in another tab: cancelling would give up a paid spot.
        const spot = await api.getTournamentRegistration(token);
        if (spot.status === 'confirmed') {
          lock.leave(spotStatusPath(publicTournamentPath(slug, tournamentId), token));
          return;
        }
        await api.cancelTournamentRegistration({ token });
      }
    } catch {
      // Already released or never held: the page is offered either way.
    }
    clearTournamentRegistrationToken(tournamentId);
    lock.stop();
    onDone();
  }
  return { pending: lock.pending !== null, retry };
}

function TournamentDetailPage({
  slug,
  tournamentId,
  paymentFailed,
}: {
  slug: string;
  tournamentId: string;
  paymentFailed: boolean;
}) {
  const [, setParams] = useQueryParams();
  const [showFailure, setShowFailure] = useState(paymentFailed);
  // Read once: a spot taken from this page is on its way to its checkout.
  const [unpaidToken] = useState(() => readTournamentRegistrationToken(tournamentId));
  const pagePath = publicTournamentPath(slug, tournamentId);
  const { data: detail, isLoading, error, refetch } = useTournament(slug, tournamentId);
  const { pending, retry } = usePaymentRetry(slug, tournamentId, () => {
    setShowFailure(false);
    setParams(new URLSearchParams());
  });

  if (isLoading) return <SkeletonTournament />;
  if (error instanceof HTTPError && error.response.status === 404) return <TournamentNotFoundState slug={slug} />;
  if (error || !detail) {
    return (
      <TournamentLoadErrorState
        onRetry={() => {
          void refetch();
        }}
      />
    );
  }
  const resume = unpaidToken && <ResumePayment kind="tournament" token={unpaidToken} pagePath={pagePath} />;
  if (showFailure) return <PaymentFailedState onRetry={() => void retry()} isRetrying={pending} resume={resume} />;

  const { tournament } = detail;
  return (
    // The fade sits on the content, not on the page column, so no skeleton fades.
    <div className="animate-fade-in flex flex-col gap-6">
      <header className="flex flex-col gap-1">
        <h1 className="text-text-primary text-2xl font-bold">{tournamentLabel(tournament.sport)}</h1>
        <p className="text-text-secondary text-sm first-letter:uppercase">{tournamentDates(tournament)}</p>
        <p className="text-text-secondary text-sm">{sportLabel(tournament.sport)}</p>
      </header>
      {tournament.status === 'cancelled' && <CancelledTournamentNotice />}
      {unpaidToken && <UnpaidSpotNotice kind="tournament" token={unpaidToken} pagePath={pagePath} />}
      {detail.categories.map((category) => (
        <CategorySection key={category.id} slug={slug} detail={detail} category={category} />
      ))}
      <BackToComplexButton slug={slug} />
    </div>
  );
}

/**
 * `/c/<slug>/tournaments/<id>`: the tournament with its categories, groups,
 * bracket and schedule, each open category linking to its own sign-up page and, when
 * the checkout returns here (`?token=...&registered=1`, `&status=pending`, or
 * `?error=payment_failed`), what became of the payment.
 */
export default function TournamentPage({ slug, tournamentId }: { slug: string; tournamentId: string }) {
  const [params] = useQueryParams();
  const token = params.get('token');
  const paymentFailed = params.get('error') === 'payment_failed';

  if (token) {
    return (
      <div className={NARROW_PAGE}>
        <RegistrationPage slug={slug} tournamentId={tournamentId} token={token} />
      </div>
    );
  }
  return (
    <div className={PAGE}>
      <TournamentDetailPage slug={slug} tournamentId={tournamentId} paymentFailed={paymentFailed} />
    </div>
  );
}
