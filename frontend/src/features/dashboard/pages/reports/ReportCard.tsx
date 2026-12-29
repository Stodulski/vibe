import { FileSpreadsheet } from 'lucide-react';
import { EmptyState } from '@/shared/components/common/EmptyState';
import { MONTH_NAMES } from './constants';
import { ReportCardShell } from './ReportCardShell';
import { ReportMobileSummary } from './ReportMobileSummary';
import { ReportDesktopTable } from './ReportDesktopTable';
import { ReportHeadline } from './ReportHeadline';
import { ReportByCourt } from './ReportByCourt';
import { ReportCardSkeleton } from './ReportCardSkeleton';
import type { ReportCardState } from './reportCardState';
import { ES_AR } from '@/shared/i18n/es_AR';
import { cn } from '@/shared/lib/utils';

const t = ES_AR;

interface ReportCardProps {
  month: number;
  year: number;
  state: ReportCardState;
  /** The figures on screen are still the previous month's. */
  isStale?: boolean | undefined;
  onRetry?: (() => void) | undefined;
}

export function ReportCard({ month, year, state, isStale = false, onRetry }: ReportCardProps) {
  const period = `${MONTH_NAMES[month - 1] ?? ''} ${String(year)}`;
  return (
    <ReportCardShell>
      <h2 className="text-text-primary mb-1 text-sm font-semibold">{t.reports.monthlyTitle}</h2>
      <p className="text-text-tertiary mb-4 text-xs" role="status">
        {isStale ? t.dashboard.reportLoadingPeriod(period) : period}
      </p>

      <div className={cn('transition-opacity', isStale && 'opacity-50')} aria-busy={isStale}>
        <ReportCardBody month={month} year={year} state={state} onRetry={onRetry} />
      </div>
    </ReportCardShell>
  );
}

function ReportCardBody({ month, year, state, onRetry }: ReportCardProps) {
  switch (state.status) {
    case 'loading':
      return <ReportCardSkeleton />;
    case 'error':
      return (
        <EmptyState
          icon={FileSpreadsheet}
          title={t.dashboard.reportLoadError}
          description={t.dashboard.reportLoadErrorDescription}
          {...(onRetry ? { actionLabel: t.layout.retry, onAction: onRetry } : {})}
        />
      );
    case 'empty':
      return (
        <EmptyState
          icon={FileSpreadsheet}
          title={t.dashboard.reportNoData}
          description={t.dashboard.reportNoDataDescription}
        />
      );
    case 'ready': {
      const { report } = state;
      const methodEntries = Object.entries(report.by_method);
      return (
        <>
          <ReportHeadline totals={report.totals} previous={report.previous_totals} />
          <ReportMobileSummary methodEntries={methodEntries} totals={report.totals} />
          <ReportDesktopTable month={month} year={year} methodEntries={methodEntries} totals={report.totals} />
          <ReportByCourt courts={report.by_court} />
        </>
      );
    }
  }
}
