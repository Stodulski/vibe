import { Panel } from '@/shared/components/common/Panel';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { ES_AR } from '@/shared/i18n/es_AR';
import { CASH_HISTORY_ROW_CLASS } from './cashLayout';

/** Loading shape of the history's `CashSessionHistoryRow`s: the span and difference, then expected and counted. */
export function CashSessionHistorySkeleton() {
  return (
    <Panel size="sm" role="status" aria-label={ES_AR.common.loading}>
      {[0, 1, 2].map((i) => (
        <div key={i} className={CASH_HISTORY_ROW_CLASS} aria-hidden="true">
          <div className="min-w-0 flex-1 space-y-1.5">
            <div className="flex h-5 items-center justify-between gap-3">
              <Skeleton className="h-4 w-32 rounded-lg" />
              <Skeleton className="h-4 w-20 rounded-lg" />
            </div>
            <div className="grid grid-cols-2 gap-x-3 sm:flex sm:gap-x-8">
              {[0, 1].map((column) => (
                <div key={column}>
                  <div className="flex h-4 items-center">
                    <Skeleton className="h-3 w-20 rounded-lg" />
                  </div>
                  <div className="flex h-4 items-center">
                    <Skeleton className="h-3 w-16 rounded-lg" />
                  </div>
                </div>
              ))}
            </div>
          </div>
          <Skeleton className="size-4 shrink-0 rounded" />
        </div>
      ))}
    </Panel>
  );
}
