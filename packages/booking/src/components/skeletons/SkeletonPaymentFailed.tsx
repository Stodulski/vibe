import { cn, messages, Skeleton } from '@vibe/ui';
import { PAYMENT_FAILED_CARD_CLASS, PAYMENT_FAILED_CLASS } from '../../pages/book-page/paymentFailedLayout';
import { BUTTON_BLOCK } from './blocks';

/**
 * `PaymentFailedScreen` before the scripts run: icon, title, text, the slot's
 * card and the actions. With the booking's token in the link the screen offers
 * three actions; without it, one.
 */
export function SkeletonPaymentFailed({ hasToken }: { hasToken: boolean }) {
  return (
    <div className={PAYMENT_FAILED_CLASS} role="status" aria-label={messages.loading}>
      <Skeleton className="size-12 rounded-full" />
      <div className="mb-4 flex w-full flex-col items-center gap-2">
        <Skeleton className="h-7 w-56" />
        <div className="flex w-full flex-col items-center">
          <Skeleton className="h-5 w-full" />
          <Skeleton className="mt-1 h-4 w-2/3" />
        </div>
      </div>
      <div className={PAYMENT_FAILED_CARD_CLASS}>
        <Skeleton className="h-4 w-24" />
        <Skeleton className="mt-2 h-5 w-32" />
        <Skeleton className="mt-0.5 h-5 w-56" />
        <Skeleton className="mt-0.5 h-5 w-20" />
      </div>
      <div className="flex w-full flex-col gap-2">
        {Array.from({ length: hasToken ? 3 : 1 }, (_, i) => (
          <Skeleton key={i} className={cn(BUTTON_BLOCK, 'rounded-full')} />
        ))}
      </div>
    </div>
  );
}
