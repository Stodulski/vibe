import type { ReactNode } from 'react';
import { Skeleton } from '../../ui/skeleton';
import { messages } from '../../../messages';
import { cn } from '../../../lib/cn';
import {
  STATUS_HERO_ANIMATED_PADDING,
  STATUS_HERO_CHILDREN,
  STATUS_HERO_COLUMN,
  STATUS_HERO_LARGE_BADGE,
  STATUS_HERO_LARGE_SPACING,
} from '../statusHeroLayout';

/** A large `StatusHero` while its data loads: badge, one title line, then the caller's content. */
export function StatusHeroSkeleton({ children }: { children?: ReactNode }) {
  return (
    <div
      className={cn(STATUS_HERO_COLUMN, 'items-center', STATUS_HERO_LARGE_SPACING, STATUS_HERO_ANIMATED_PADDING)}
      role="status"
      aria-label={messages.loading}
    >
      <Skeleton className={cn('rounded-full', STATUS_HERO_LARGE_BADGE)} />
      <Skeleton className="h-8 w-56 rounded-lg" />
      {children && <div className={cn(STATUS_HERO_CHILDREN, 'items-center')}>{children}</div>}
    </div>
  );
}
