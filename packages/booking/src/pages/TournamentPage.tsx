import { useState } from 'react';
import { HTTPError } from 'ky';
import { useTournament } from '../hooks/useTournament';
import { useTournamentRegistration } from '../hooks/useTournamentRegistration';
import { HeldSpotPayment, ResumePayment, UnpaidSpotNotice } from '../components/registration/ResumePayment';
import { useQueryParams } from '../lib/navigation';
import { publicTournamentPath } from '../lib/publicPaths';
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
  const [unpaidToken, setUnpaidToken] = useState(() => readTournamentRegistrationToken(tournamentId));
  const pagePath = publicTournamentPath(slug, tournamentId);
  const { data: detail, isLoading, error, refetch } = useTournament(slug, tournamentId);
  const startOver = () => {
    clearTournamentRegistrationToken(tournamentId);
    setUnpaidToken(null);
    setShowFailure(false);
    setParams(new URLSearchParams());
  };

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
  const spotActions = unpaidToken ? (
    <ResumePayment kind="tournament" token={unpaidToken} pagePath={pagePath} onReleased={startOver} />
  ) : undefined;
  if (showFailure) return <PaymentFailedState onStartOver={startOver} spotActions={spotActions} />;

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
