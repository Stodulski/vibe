import { AlertTriangle } from 'lucide-react';
import { PageHeader } from '@/shared/components/common/PageHeader';
import { EmptyState } from '@/shared/components/common/EmptyState';
import { StaleDataNotice } from '@/shared/components/common/StaleDataNotice';
import { usePageTitle } from '@/shared/hooks/usePageTitle';
import { ES_AR } from '@/shared/i18n/es_AR';
import { publicComplexUrl } from '@/shared/lib/publicPaths';
import { useSelectedComplex } from '@/features/complex';
import { useDashboardStats, useClientInsights } from '@/features/dashboard';
import { useProfileChecklistLoading } from '../components/profile-checklist/useProfileChecklistLoading';
import { PublicLinkBar } from './dashboard/PublicLinkBar';
import { usePublicLink } from './dashboard/usePublicLink';
import { DashboardContent } from './dashboard/DashboardContent';
import { DashboardContentSkeleton } from './dashboard/DashboardContentSkeleton';

const t = ES_AR;

export default function DashboardPage() {
  usePageTitle(t.dashboard.title);
  const { complex, selectedComplexId } = useSelectedComplex();
  const { data: stats, isLoading, isError, refetch } = useDashboardStats(selectedComplexId);
  const {
    data: clientInsights,
    isLoading: clientsLoading,
    isError: clientsError,
    refetch: refetchClients,
  } = useClientInsights(selectedComplexId);
  const checklistLoading = useProfileChecklistLoading(complex);
  const publicUrl = complex?.slug ? publicComplexUrl(complex.slug) : null;
  const link = usePublicLink(selectedComplexId ?? '', complex?.name ?? '', publicUrl ?? '');
  if (!selectedComplexId) return null;

  return (
    <div>
      <PageHeader title={t.dashboard.title} />

      {publicUrl && (
        <PublicLinkBar
          publicUrl={publicUrl}
          copied={link.copied}
          onCopy={() => {
            void link.copy();
          }}
          onShare={() => void link.share()}
        />
      )}

      {isError && stats && <StaleDataNotice onRetry={() => refetch()} />}

      {isError && !stats ? (
        <EmptyState
          icon={AlertTriangle}
          title={t.common.loadError}
          description={t.common.loadErrorDescription}
          actionLabel={t.layout.retry}
          onAction={() => {
            void refetch();
          }}
        />
      ) : isLoading || !stats || checklistLoading ? (
        <DashboardContentSkeleton />
      ) : (
        <DashboardContent
          stats={stats}
          selectedComplexId={selectedComplexId}
          complex={complex}
          clientInsights={clientInsights}
          clientsLoading={clientsLoading}
          clientsError={clientsError && clientInsights === undefined}
          onRetryClients={() => {
            void refetchClients();
          }}
          linkShared={link.shared}
          onShare={() => void link.share()}
        />
      )}
    </div>
  );
}
