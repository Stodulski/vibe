import { Skeleton } from '@/shared/components/ui/skeleton';
import { PUBLIC_LINK_BAR_CLASS } from '../../components/dashboardLayout';

/** Loading stand-in for `PublicLinkBar`: the URL, then the copy and share buttons. */
export function PublicLinkBarSkeleton() {
  return (
    <div className={PUBLIC_LINK_BAR_CLASS}>
      <Skeleton className="h-4 w-48 rounded-lg" />
      <Skeleton className="h-8 w-9 rounded-full sm:w-28 pointer-coarse:h-11" />
      <Skeleton className="h-8 w-9 rounded-full sm:w-28 pointer-coarse:h-11" />
    </div>
  );
}
