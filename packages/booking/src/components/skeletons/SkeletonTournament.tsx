import { cn, messages, Skeleton } from '@vibe/ui';
import { CATEGORY_CARD_CLASS } from '../tournaments/categoryLayout';
import { BUTTON_BLOCK } from './blocks';

/**
 * The tournament page while it loads, inside the page's own column: the
 * left-aligned header, two category cards and the way back to the complex.
 */
export function SkeletonTournament() {
  return (
    <div className="flex flex-col gap-6" role="status" aria-label={messages.loading}>
      <div className="flex flex-col gap-1">
        <Skeleton className="h-8 w-56" />
        <Skeleton className="h-5 w-44" />
        <Skeleton className="h-5 w-20" />
      </div>
      {Array.from({ length: 2 }, (_, i) => (
        <div key={i} className={CATEGORY_CARD_CLASS}>
          <div className="flex flex-col gap-1">
            <Skeleton className="h-7 w-48" />
            <Skeleton className="h-5 w-40" />
            <Skeleton className="h-5 w-32" />
            <Skeleton className="h-5 w-52" />
            {/* On a phone the match format wraps and the spots left go under the price. */}
            <Skeleton className="h-5 w-20 sm:hidden" />
            <Skeleton className="mt-1 h-6 w-36" />
            <Skeleton className="h-5 w-28 sm:hidden" />
          </div>
          <Skeleton className={cn(BUTTON_BLOCK, 'rounded-full sm:w-36')} />
        </div>
      ))}
      <Skeleton className={cn(BUTTON_BLOCK, 'rounded-full')} />
    </div>
  );
}
