import { Skeleton } from '@/shared/components/ui/skeleton';
import { cn } from '@/shared/lib/utils';
import { SELL_CATALOG_CLASS, SELL_FILTER_BAR_CLASS, SELL_TILE_GRID_CLASS } from './sellLayout';

const TILE_COUNT = 8;

/** Loading shape of `SellProductGrid`: search box, category chips, then list rows below `sm` and a 3 / 4 column tile grid above. */
export function SellProductGridSkeleton() {
  return (
    <div className={cn('min-w-0', SELL_CATALOG_CLASS)}>
      <div className={cn(SELL_FILTER_BAR_CLASS, 'border-transparent')}>
        <Skeleton className="h-10 w-full rounded-xl pointer-coarse:h-11" />
        <div className="flex gap-1.5 overflow-hidden pb-3">
          {[0, 1, 2, 3, 4].map((i) => (
            <Skeleton key={i} className="h-8 w-24 shrink-0 rounded-full pointer-coarse:h-11" />
          ))}
        </div>
      </div>
      <div className={SELL_TILE_GRID_CLASS}>
        {Array.from({ length: TILE_COUNT }, (_, i) => (
          <Skeleton key={i} className="h-[58px] rounded-2xl sm:h-24" />
        ))}
      </div>
    </div>
  );
}
