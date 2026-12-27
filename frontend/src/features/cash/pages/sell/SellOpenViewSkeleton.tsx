import { ES_AR } from '@/shared/i18n/es_AR';
import { SellBookingBalancesSkeleton } from '../../components/sell/SellBookingBalancesSkeleton';
import { SellCartSkeleton } from '../../components/sell/SellCartSkeleton';
import { SellProductGridSkeleton } from '../../components/sell/SellProductGridSkeleton';
import { SELL_LAYOUT_CLASS } from '../../components/sell/sellLayout';

const t = ES_AR;

/** Loading stand-in for the sell page body: today's bookings and the catalog, plus the cart column from `lg`. */
export function SellOpenViewSkeleton() {
  return (
    <div role="status" aria-label={t.common.loading} className={SELL_LAYOUT_CLASS}>
      <div className="min-w-0 space-y-8">
        <SellBookingBalancesSkeleton />
        <SellProductGridSkeleton />
      </div>
      <SellCartSkeleton />
    </div>
  );
}
