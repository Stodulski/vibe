import { Skeleton } from '@/shared/components/ui/skeleton';
import { cn } from '@/shared/lib/utils';
import { PaymentOverviewShell } from './PaymentOverviewShell';
import { PAYMENT_OVERVIEW_TONE_CLASS } from './dashboardLayout';

/** Loading shape of `PaymentOverview`. The floor is the measured loaded height: ~328px stacked, ~368px beside `TodayBookings`. */
export function PaymentOverviewSkeleton() {
  return (
    <PaymentOverviewShell
      className={cn(
        PAYMENT_OVERVIEW_TONE_CLASS,
        'min-h-[328px] gap-4 lg:min-h-[368px] [&_[data-slot=skeleton]]:bg-black/15',
      )}
    >
      <Skeleton className="h-8 w-40 rounded-lg" />
      <Skeleton className="h-16 w-full rounded-xl" />
      <Skeleton className="h-4 w-full rounded-lg" />
      <Skeleton className="h-4 w-3/4 rounded-lg" />
    </PaymentOverviewShell>
  );
}
