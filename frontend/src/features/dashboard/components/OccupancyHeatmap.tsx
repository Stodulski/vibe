import { useState } from 'react';
import { AlertTriangle } from 'lucide-react';
import { ES_AR } from '@/shared/i18n/es_AR';
import { cn } from '@/shared/lib/utils';
import { useOccupancyData } from '../hooks/useOccupancyData';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { Button } from '@/shared/components/ui/button';
import { TooltipProvider } from '@/shared/components/ui/tooltip';
import { useHeatmapData } from './occupancy-heatmap/useHeatmapData';
import { HeatmapSummary } from './occupancy-heatmap/HeatmapSummary';
import { DesktopHeatmap } from './occupancy-heatmap/DesktopHeatmap';
import { MobileHeatmap } from './occupancy-heatmap/MobileHeatmap';
import { HeatmapLegend } from './occupancy-heatmap/HeatmapLegend';
import { OccupancyHeatmapPanel } from './OccupancyHeatmapPanel';
import { OCCUPANCY_HEATMAP_LOADING_CLASS } from './occupancyHeatmapLayout';

const t = ES_AR;

interface OccupancyHeatmapProps {
  complexId: string;
}

function OccupancyHeatmap({ complexId }: OccupancyHeatmapProps) {
  const [expanded, setExpanded] = useState(true);
  const { data: occupancy, isLoading, isError, refetch } = useOccupancyData(complexId);
  const { dataMap, peakDay, peakHour, avgOccupancy } = useHeatmapData(occupancy);

  if (isError && !occupancy) {
    return (
      <OccupancyHeatmapPanel
        className="flex flex-col items-center justify-center gap-2 text-center"
        aria-label={t.dashboard.occupancy}
      >
        <AlertTriangle className="text-error-icon size-5" aria-hidden="true" />
        <p className="text-text-tertiary text-sm">{t.common.loadError}</p>
        <Button
          variant="outline"
          size="sm"
          onClick={() => {
            void refetch();
          }}
        >
          {t.layout.retry}
        </Button>
      </OccupancyHeatmapPanel>
    );
  }

  return (
    <OccupancyHeatmapPanel
      className={isLoading && expanded ? OCCUPANCY_HEATMAP_LOADING_CLASS : undefined}
      aria-label={t.dashboard.occupancy}
    >
      <HeatmapSummary
        isLoading={isLoading}
        avgOccupancy={avgOccupancy}
        peakDay={peakDay}
        peakHour={peakHour}
        expanded={expanded}
        onToggle={() => {
          setExpanded((v) => !v);
        }}
      />

      {/* Full heatmap — expandable */}
      {expanded && (
        <div id="occupancy-heatmap-panel" className={cn('animate-fade-in mt-5', isLoading && 'flex flex-1 flex-col')}>
          {isLoading ? (
            <Skeleton className="min-h-[300px] w-full flex-1 rounded-xl" />
          ) : (
            <TooltipProvider delayDuration={100}>
              <DesktopHeatmap dataMap={dataMap} />
              <MobileHeatmap dataMap={dataMap} />
              <HeatmapLegend />
            </TooltipProvider>
          )}
        </div>
      )}
    </OccupancyHeatmapPanel>
  );
}

export default OccupancyHeatmap;
