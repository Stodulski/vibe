import { Skeleton } from '@/shared/components/ui/skeleton';
import { OccupancyHeatmapPanel } from './OccupancyHeatmapPanel';
import { OCCUPANCY_HEATMAP_LOADING_CLASS } from './occupancyHeatmapLayout';

/** Loading shape of `OccupancyHeatmap`. */
export function OccupancyHeatmapSkeleton() {
  return (
    <OccupancyHeatmapPanel className={OCCUPANCY_HEATMAP_LOADING_CLASS} aria-hidden="true">
      <Skeleton className="min-h-[300px] w-full flex-1 rounded-xl" />
    </OccupancyHeatmapPanel>
  );
}
