import { BackLinkSkeleton } from '@/shared/components/common/BackLinkSkeleton';
import { TournamentDetailBodySkeleton } from '../components/TournamentDetailBodySkeleton';
import { TOURNAMENT_DETAIL_CLASS } from '../lib/tournamentLayout';

/** What `TournamentDetailPage` draws while it loads: the back link, then the body (header included). */
export function TournamentDetailPageSkeleton() {
  return (
    <div className={TOURNAMENT_DETAIL_CLASS}>
      <BackLinkSkeleton />
      <TournamentDetailBodySkeleton />
    </div>
  );
}
