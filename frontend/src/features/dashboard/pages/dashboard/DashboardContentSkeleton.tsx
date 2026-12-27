import { Skeleton } from '@/shared/components/ui/skeleton';
import { ES_AR } from '@/shared/i18n/es_AR';
import { OccupancyHeatmapSkeleton } from '../../components/OccupancyHeatmapSkeleton';
import { PaymentOverviewSkeleton } from '../../components/PaymentOverviewSkeleton';
import { TodayBookingsSkeleton } from '../../components/TodayBookingsSkeleton';
import { TrendsRowSkeleton } from '../../components/TrendsRowSkeleton';
import { DASHBOARD_STACK_CLASS, OPERATIONS_GRID_CLASS, TRENDS_SECTION_CLASS } from '../../components/dashboardLayout';

const t = ES_AR;

/** Mirrors `DashboardContent`'s desktop-only trends block (heading bar, then the cards). */
function TrendsSkeleton() {
  return (
    <div className={TRENDS_SECTION_CLASS}>
      <Skeleton className="h-4 w-20 rounded-lg" />
      <TrendsRowSkeleton />
      <OccupancyHeatmapSkeleton />
    </div>
  );
}

/**
 * Matches `DashboardContent` in the order of what loads: the payment card next
 * to the today-bookings panel, then the `hidden md:flex` trends block. The
 * profile checklist and the low-stock notice have no placeholder: most owners
 * have neither, and a block that never arrives pulls the page up.
 */
export function DashboardContentSkeleton() {
  return (
    <div role="status" aria-label={t.common.loading} className={DASHBOARD_STACK_CLASS}>
      <div className={OPERATIONS_GRID_CLASS}>
        <PaymentOverviewSkeleton />
        <TodayBookingsSkeleton />
      </div>
      <TrendsSkeleton />
    </div>
  );
}
