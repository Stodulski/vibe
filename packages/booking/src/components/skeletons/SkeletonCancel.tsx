import { cn, messages, Skeleton } from '@vibe/ui';
import { CANCEL_CARD_CLASS, CANCEL_PAGE_CLASS } from '../../pages/book-cancel-page/cancelLayout';
import { BUTTON_BLOCK } from './blocks';

/** The cancel page while the booking loads: `CancelForm`'s header, card bands and two buttons. */
export function SkeletonCancel() {
  return (
    <div className={CANCEL_PAGE_CLASS} role="status" aria-label={messages.loading}>
      <div className="flex flex-col items-center gap-3">
        <Skeleton className="size-16 rounded-full" />
        <Skeleton className="h-7 w-52 sm:h-8" />
      </div>
      <div className={CANCEL_CARD_CLASS}>
        <div className="pb-3">
          <Skeleton className="h-5 w-32" />
        </div>
        <div className="py-3">
          <Skeleton className="h-5 w-44" />
          <Skeleton className="h-9 w-52" />
        </div>
        <div className="space-y-1 py-3">
          <Skeleton className="h-6 w-32" />
          <Skeleton className="h-5 w-20" />
          <Skeleton className="h-5 w-24" />
          <Skeleton className="h-5 w-28" />
        </div>
        <div className="py-3">
          <Skeleton className="h-5 w-full" />
        </div>
      </div>
      <div className="space-y-3">
        <Skeleton className={cn(BUTTON_BLOCK, 'rounded-full')} />
        <Skeleton className={cn(BUTTON_BLOCK, 'rounded-full')} />
      </div>
    </div>
  );
}
