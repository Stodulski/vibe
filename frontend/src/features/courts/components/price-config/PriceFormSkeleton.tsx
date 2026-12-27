import { Skeleton } from '@/shared/components/ui/skeleton';
import { ES_AR } from '@/shared/i18n/es_AR';
import { ALL_DAYS } from './days';
import { PRICE_DAY_CLASS, PRICE_ROW_CLASS } from './priceRowLayout';

/** Loading shape of the price dialog's form: the hint, one row per day, then cancel and save. */
export function PriceFormSkeleton() {
  return (
    <div role="status" aria-label={ES_AR.common.loading} className="space-y-5">
      <div className="flex h-4 items-center">
        <Skeleton className="h-3 w-56 rounded-lg" />
      </div>
      <div aria-hidden="true">
        {ALL_DAYS.map(({ value }) => (
          <div key={value} className={PRICE_DAY_CLASS}>
            <div className={PRICE_ROW_CLASS}>
              <Skeleton className="h-4 w-10 rounded-lg sm:w-16" />
              <div className="flex shrink-0 items-center gap-2">
                <Skeleton className="h-10 w-32 rounded-xl pointer-coarse:h-11" />
                <Skeleton className="size-11 rounded-lg sm:size-9" />
                <Skeleton className="size-11 rounded-lg sm:size-9" />
              </div>
            </div>
          </div>
        ))}
      </div>
      <div className="border-border-subtle flex flex-col-reverse gap-3 border-t pt-4 sm:flex-row sm:justify-end">
        <Skeleton className="h-9 w-full rounded-full sm:w-24 pointer-coarse:h-11" />
        <Skeleton className="h-9 w-full rounded-full sm:w-24 pointer-coarse:h-11" />
      </div>
    </div>
  );
}
