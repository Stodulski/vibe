import { LoadingSpinner } from '@/shared/components/common/LoadingSpinner';
import { SkeletonPage } from '@/shared/components/common/Skeletons';

export function PageLoader() {
  return <SkeletonPage />;
}

// Onboarding and the Mercado Pago callback have no dashboard shell and both
// open on a centred spinner, so their chunk loads behind one too.
export function StandalonePageLoader() {
  return (
    <div className="bg-bg-base flex min-h-dvh items-center justify-center">
      <LoadingSpinner size="lg" />
    </div>
  );
}

// Public/auth chunks are small enough that a Suspense fallback would just
// be a flash between two loaders — the index.html skeleton already covers
// first paint, so render nothing while these resolve.
export function PublicPageLoader() {
  return null;
}
