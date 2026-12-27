import { Skeleton } from '@/shared/components/ui/skeleton';
import { SELL_BOOKINGS_ITEM_CLASS, SELL_BOOKINGS_LIST_CLASS } from './sellLayout';

/** Loading shape of the search box above the bookings. */
export function SellBookingSearchSkeleton() {
  return <Skeleton className="h-10 w-full rounded-xl pointer-coarse:h-11" />;
}

/** Loading shape of one booking card. */
export function SellBookingCardSkeleton() {
  return <div aria-hidden="true" className="border-border-subtle bg-bg-subtle h-28 animate-pulse rounded-2xl border" />;
}

/** Loading shape of `SellBookingBalances` for the page skeleton: heading, search box and two cards. */
export function SellBookingBalancesSkeleton() {
  return (
    <div className="min-w-0">
      <Skeleton className="mb-3 h-6 w-32 rounded-lg" />
      <div className="space-y-3">
        <SellBookingSearchSkeleton />
        <div className="overflow-hidden pb-3">
          <div className={SELL_BOOKINGS_LIST_CLASS}>
            {[0, 1].map((slot) => (
              <div key={slot} className={SELL_BOOKINGS_ITEM_CLASS}>
                <SellBookingCardSkeleton />
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
