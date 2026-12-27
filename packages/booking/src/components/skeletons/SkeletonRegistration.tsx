import { Skeleton, StatusHeroSkeleton } from '@vibe/ui';

/** A returning sign-up while its registration loads: the status screen and its card. */
export function SkeletonRegistration() {
  return (
    <StatusHeroSkeleton>
      <Skeleton className="h-44 w-full rounded-2xl" />
    </StatusHeroSkeleton>
  );
}
