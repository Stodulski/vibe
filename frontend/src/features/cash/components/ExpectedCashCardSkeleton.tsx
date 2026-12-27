import { Skeleton } from '@/shared/components/ui/skeleton';
import { cn } from '@/shared/lib/utils';
import { ExpectedCashCardShell } from './ExpectedCashCardShell';
import { EXPECTED_CASH_TONE_CLASS } from './cashLayout';

/**
 * Loading shape of `ExpectedCashCard`: the opened-at line, the big figure, the terms list and, for a closed session,
 * the counted amount and the difference.
 */
export function ExpectedCashCardSkeleton({ closed = false }: { closed?: boolean }) {
  return (
    <ExpectedCashCardShell className={cn(EXPECTED_CASH_TONE_CLASS, '[&_[data-slot=skeleton]]:bg-black/15')}>
      <Skeleton className="h-5 w-48 rounded-lg" />
      <div className="space-y-1">
        <Skeleton className="h-5 w-32 rounded-lg" />
        <Skeleton className="h-9 w-48 rounded-lg sm:h-10" />
      </div>
      <div className="border-border-subtle space-y-2 border-t pt-4">
        {[0, 1, 2].map((i) => (
          <div key={i} className="flex items-center justify-between gap-4">
            <Skeleton className="h-5 w-32 rounded-lg" />
            <Skeleton className="h-5 w-20 rounded-lg" />
          </div>
        ))}
      </div>
      {closed && (
        <div className="border-border-subtle space-y-3 border-t pt-4">
          <div className="flex items-center justify-between gap-4">
            <Skeleton className="h-5 w-32 rounded-lg" />
            <Skeleton className="h-5 w-20 rounded-lg" />
          </div>
          <Skeleton className="h-10 w-full rounded-xl" />
        </div>
      )}
    </ExpectedCashCardShell>
  );
}
