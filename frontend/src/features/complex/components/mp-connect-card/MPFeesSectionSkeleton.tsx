import { Skeleton } from '@/shared/components/ui/skeleton';
import { MP_FEES_CLASS } from './mpFeesLayout';

/** Loading shape of `MPFeesSection`: title, the table's header and four rows (the usual count), then the two notes. */
export function MPFeesSectionSkeleton() {
  return (
    <div className={MP_FEES_CLASS} aria-hidden="true">
      <div className="flex h-4 items-center">
        <Skeleton className="h-3 w-48 rounded-lg" />
      </div>
      <div>
        <div className="border-border-subtle flex h-[25px] items-start justify-between border-b">
          <Skeleton className="h-3 w-16 rounded-lg" />
          <Skeleton className="h-3 w-12 rounded-lg" />
        </div>
        {[0, 1, 2, 3].map((i) => (
          <div
            key={i}
            className="border-border-subtle/50 flex h-[37px] items-center justify-between border-b last:border-0"
          >
            <Skeleton className="h-4 w-20 rounded-lg" />
            <Skeleton className="h-4 w-12 rounded-lg" />
          </div>
        ))}
      </div>
      <Skeleton className="h-3 w-3/4 rounded-lg" />
      <Skeleton className="h-3 w-1/2 rounded-lg" />
    </div>
  );
}
