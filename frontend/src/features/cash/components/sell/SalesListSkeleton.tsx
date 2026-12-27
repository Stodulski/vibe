import { Panel } from '@/shared/components/common/Panel';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { ES_AR } from '@/shared/i18n/es_AR';
import { SALE_ROW_CLASS } from './sellLayout';

/** Loading shape of the shift's sales: the date line and an item beside the total and the void button. */
export function SalesListSkeleton() {
  return (
    <Panel size="sm" role="status" aria-label={ES_AR.common.loading}>
      {[0, 1, 2].map((i) => (
        <div key={i} className={SALE_ROW_CLASS} aria-hidden="true">
          <div className="min-w-0 space-y-0.5">
            <Skeleton className="h-4 w-40 rounded-lg" />
            <Skeleton className="h-5 w-32 rounded-lg" />
          </div>
          <div className="flex shrink-0 flex-col items-end gap-1.5">
            <Skeleton className="h-5 w-16 rounded-lg" />
            <Skeleton className="h-6 w-14 rounded-full pointer-coarse:h-11" />
          </div>
        </div>
      ))}
    </Panel>
  );
}
