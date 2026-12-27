import { PageHeaderSkeleton } from '@/shared/components/common/PageHeaderSkeleton';
import { PAGE_HEADER_ACTION_SKELETON_CLASS } from '@/shared/components/common/pageHeaderLayout';
import { cn } from '@/shared/lib/utils';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { ES_AR } from '@/shared/i18n/es_AR';
import { CourtGridSkeleton } from '../components/CourtGridSkeleton';

/**
 * What `CourtsPage` draws while it loads, chrome included: the header (mobile
 * title, create button at every width) and the list.
 */
export function CourtsPageSkeleton() {
  return (
    <div role="status" aria-label={ES_AR.common.loading}>
      <PageHeaderSkeleton actions={<Skeleton className={cn(PAGE_HEADER_ACTION_SKELETON_CLASS, 'sm:w-40')} />} />
      <CourtGridSkeleton />
    </div>
  );
}
