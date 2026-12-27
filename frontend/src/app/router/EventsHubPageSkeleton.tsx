import { PageHeaderSkeleton } from '@/shared/components/common/PageHeaderSkeleton';
import { PAGE_HEADER_ACTION_SKELETON_CLASS } from '@/shared/components/common/pageHeaderLayout';
import { cn } from '@/shared/lib/utils';
import { Skeleton } from '@/shared/components/ui/skeleton';
// Deep imports on purpose: routeSkeletons loads eagerly, and the events barrel would
// drag the real create and detail components into the main bundle.
import { EventListSkeleton } from '@/features/events/components/EventListSkeleton';
import { EVENTS_PAGE_CLASS } from '@/features/events/lib/eventLayout';
import { EventsHubFiltersSkeleton } from './EventsHubFiltersSkeleton';

/** What `EventsHubPage` draws while it loads: the header with its create button, the filters with the window, then the list. */
export function EventsHubPageSkeleton() {
  return (
    <div>
      <PageHeaderSkeleton actions={<Skeleton className={cn(PAGE_HEADER_ACTION_SKELETON_CLASS, 'sm:w-36')} />} />
      <div className={EVENTS_PAGE_CLASS}>
        <EventsHubFiltersSkeleton />
        <EventListSkeleton />
      </div>
    </div>
  );
}
