import { cn, Skeleton, StatusHeroSkeleton } from '@vibe/ui';
import { SUCCESS_ACTIONS_CLASS } from '../booking-confirmed/successLayout';
import { TicketStub } from '../ticket/TicketParts';
import { TICKET_SURFACE_CLASS } from '../ticket/ticketLayout';
import { BUTTON_BLOCK, INK_BLOCK } from './blocks';

/** The success page while the booking's status loads, shaped like the confirmed booking's ticket. */
export function SkeletonBookSuccess() {
  return (
    <StatusHeroSkeleton>
      <div className="w-full max-w-sm">
        <div className={TICKET_SURFACE_CLASS}>
          <div className="space-y-6">
            <Skeleton className={cn('h-5 w-32', INK_BLOCK)} />
            <div>
              <Skeleton className={cn('h-5 w-44', INK_BLOCK)} />
              <Skeleton className={cn('h-9 w-52', INK_BLOCK)} />
            </div>
            <div>
              <Skeleton className={cn('h-6 w-40', INK_BLOCK)} />
              <div className="mt-2 flex gap-1.5">
                <Skeleton className={cn('h-5.5 w-16 rounded-full', INK_BLOCK)} />
                <Skeleton className={cn('h-5.5 w-20 rounded-full', INK_BLOCK)} />
              </div>
            </div>
          </div>
          <TicketStub />
          <div className="space-y-3">
            <Skeleton className={cn('h-5 w-full', INK_BLOCK)} />
            <Skeleton className={cn('h-5 w-full', INK_BLOCK)} />
          </div>
        </div>
        {/* The cancellation line under the ticket. */}
        <Skeleton className="mx-auto mt-6 h-5 w-2/3" />
      </div>
      <div className={SUCCESS_ACTIONS_CLASS}>
        <Skeleton className={cn(BUTTON_BLOCK, 'rounded-xl sm:flex-1')} />
        <Skeleton className={cn(BUTTON_BLOCK, 'rounded-xl sm:w-36')} />
      </div>
    </StatusHeroSkeleton>
  );
}
