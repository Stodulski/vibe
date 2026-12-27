import { useEffect, useMemo } from 'react';
import { BookingConfirmed } from '../components/BookingConfirmed';
import { resolveBookingStatusView, type BookingStatusView } from '../components/booking-confirmed/statusView';
import { statusViewTitle } from '../components/booking-confirmed/statusTitle';
import { readStoredBookingInfo } from '../lib/storedBookingInfo';
import { useBookingStatus } from '../hooks/useBookingStatus';
import { publicComplexPath } from '../lib/publicPaths';
import { navigateTo, useQueryParams } from '../lib/navigation';
import { readBookingResult } from '../lib/handoff';
import { useHasMounted } from '../hooks/useHasMounted';

export default function BookSuccessPage({ slug }: { slug: string }) {
  const [searchParams] = useQueryParams();

  // The result is parked by the confirm page for this slug (no-deposit flow). It
  // is read once, at mount, so a refresh still shows the same booking.
  const result = useMemo(() => readBookingResult(slug), [slug]);

  // token comes from the result (no-deposit flow) or searchParams (MP redirect)
  const token = result?.token ?? searchParams.get('token') ?? null;

  // bookingInfo: from the result (no-deposit flow) or sessionStorage (MP redirect)
  const bookingInfo = result?.bookingInfo ?? readStoredBookingInfo();

  // MercadoPago redirects here with `?status=pending` when the payment
  // itself is still under review on their end (e.g. a cash voucher or bank
  // transfer) — a state that can take days, not the few seconds the normal
  // webhook lag takes. Read it so that case gets its own message instead of
  // eventually falling into the "processing" timeout copy, which promises
  // "a few minutes".
  const paymentUnderReview = searchParams.get('status') === 'pending';

  const {
    data: bookingStatus,
    isLoading,
    isError,
    timedOut,
    linkExpired,
    linkNotFound,
    refetch,
  } = useBookingStatus(token);

  // The stored token can only be read in the browser, so a missing one is not
  // judged before mount.
  const mounted = useHasMounted();
  const resolved = resolveBookingStatusView({
    status: bookingStatus?.status,
    collectionStatus: bookingStatus?.collection_status,
    isLoading,
    isError,
    timedOut,
    paymentUnderReview,
    linkExpired,
    linkNotFound,
  });
  // With no token the query never runs, so loading would never end.
  const view: BookingStatusView =
    mounted && !token && resolved.kind === 'loading' ? { kind: 'link_not_found' } : resolved;

  // The server can only guess the title; the tab follows the screen once the
  // status is known.
  const title = statusViewTitle(view, bookingStatus?.collection_status);
  const loading = view.kind === 'loading';
  useEffect(() => {
    // Nothing is known yet, so the server's title stays.
    if (loading) return;
    document.title = `${title} - Vibe`;
  }, [title, loading]);

  function handleRetry() {
    navigateTo(publicComplexPath(slug), { replace: true });
  }

  return (
    <div className="w-full">
      <BookingConfirmed
        view={view}
        status={bookingStatus?.status}
        collectionStatus={bookingStatus?.collection_status}
        bookingInfo={bookingInfo}
        bookingDetails={bookingStatus}
        token={token}
        slug={slug}
        onRetry={handleRetry}
        onStatusRetry={() => {
          void refetch();
        }}
      />
    </div>
  );
}
