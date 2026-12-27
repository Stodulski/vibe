import { Skeleton } from '@/shared/components/ui/skeleton';
import { PRODUCTS_FILTERS_CLASS, PRODUCTS_SEARCH_BAR_CLASS } from './productsPageLayout';

/** Loading stand-in for `ProductsSearchBar`: the search input and the status buttons. */
export function ProductsSearchBarSkeleton() {
  return (
    <div className={PRODUCTS_SEARCH_BAR_CLASS}>
      <div className="flex-1">
        <Skeleton className="h-10 w-full rounded-xl pointer-coarse:h-11" />
      </div>
      <div className={PRODUCTS_FILTERS_CLASS}>
        <Skeleton className="h-8 w-20 rounded-full pointer-coarse:h-11" />
        <Skeleton className="h-8 w-24 rounded-full pointer-coarse:h-11" />
      </div>
    </div>
  );
}
