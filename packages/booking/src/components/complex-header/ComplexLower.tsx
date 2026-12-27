import { lazy, Suspense, useContext, useId } from 'react';
import { ErrorBoundary, Skeleton } from '@vibe/ui';
import { ExternalLink } from 'lucide-react';
import type { CourtWithPrices, PublicComplex, Schedule } from '../../api/types';
import { BookingConfigContext } from '../../config';
import { useHasMounted } from '../../hooks/useHasMounted';
import { orderedAmenities } from '../../lib/amenities';
import { complexSummary } from '../../lib/complexSummary';
import { BOOKING_MESSAGES } from '../../messages';
import { AmenityList } from './AmenityList';

const t = BOOKING_MESSAGES;

const ComplexMap = lazy(() => import('../ComplexMap').then((m) => ({ default: m.ComplexMap })));

function googleMapsSearchUrl(latitude: number, longitude: number) {
  return `https://www.google.com/maps/search/?api=1&query=${String(latitude)},${String(longitude)}`;
}

/** The owner's description of the club, as plain text with the line breaks they typed. */
function ComplexAbout({ description, className }: { description: string; className?: string | undefined }) {
  const aboutId = useId();
  return (
    <section aria-labelledby={aboutId} className={className}>
      <h2 id={aboutId} className="sr-only">
        {t.complex.aboutSection}
      </h2>
      <p className="text-text-secondary text-sm leading-relaxed whitespace-pre-line">{description}</p>
    </section>
  );
}

/**
 * The owner's description of the club, its services and its location: what a
 * visitor checks once the hours are known. The description is the one the
 * owner writes in Configuración, which promises it is shown on this page.
 *
 * The page renders it once, after the booking, at every width. Its place in
 * the markup is its place on screen and in the focus order, so no CSS moves it.
 *
 * When the owner wrote no description, a summary built from the club's own data
 * (`complexSummary`) takes its place, so every club's page carries text of its own.
 *
 * Renders nothing when the club has no description, no summary, no services and no
 * coordinates.
 *
 * `divided` draws a rule above the first block: the caller sets it when what
 * comes before is not a card.
 */
interface ComplexLowerProps {
  complex: PublicComplex;
  courts?: readonly CourtWithPrices[];
  schedules?: readonly Schedule[];
  divided?: boolean;
}

/** The owner's description when they wrote one, else the summary built from the club's data. */
function aboutText(complex: PublicComplex, courts: readonly CourtWithPrices[], schedules: readonly Schedule[]): string {
  const owner = complex.description?.trim() ?? '';
  return owner !== '' ? owner : (complexSummary(complex, courts, schedules) ?? '');
}

export function ComplexLower({ complex, courts = [], schedules = [], divided = false }: ComplexLowerProps) {
  const hasAmenities = orderedAmenities(complex.amenities).length > 0;
  const hasMap = complex.latitude != null && complex.longitude != null;
  const description = aboutText(complex, courts, schedules);
  // Optional: this also renders on its own (tests, previews), without a BookingRoot.
  const reportError = useContext(BookingConfigContext)?.reportError;
  // Leaflet touches `window` when it loads, so the map is requested only after
  // mount. The server markup and the first client render both show the skeleton.
  const mapMounted = useHasMounted();

  if (!description && !hasAmenities && !hasMap) return null;

  // A rule above the first block only when asked: after the hour grid it marks
  // where the booking ends; after a card, the card's own edge already does.
  const rule = divided ? 'border-border-subtle border-t pt-5' : undefined;

  return (
    <div className="mt-6 sm:mt-10">
      {description && <ComplexAbout description={description} className={rule} />}

      {hasAmenities && (
        <section className={description ? 'mt-6' : rule}>
          <h2 className="sr-only">{t.complex.amenitiesSection}</h2>
          <AmenityList amenities={complex.amenities} />
        </section>
      )}

      {complex.latitude != null && complex.longitude != null && (
        <div className="mt-6 first:mt-0">
          {/*
            Leaflet is a third-party map widget loaded lazily; a failure in it (a
            bad tile server, a bundling issue) must not take down the rest of the
            club's page with it — see routeHelpers.tsx's own per-page ErrorBoundary
            for the equivalent guard one level up.
          */}
          <div className="border-primary-500 overflow-hidden rounded-xl border">
            {mapMounted ? (
              <ErrorBoundary
                onError={(error, info) => reportError?.(error, { componentStack: info.componentStack })}
                fallback={
                  <div className="bg-bg-subtle text-text-secondary flex h-[200px] w-full items-center justify-center text-center text-sm">
                    {t.publicBooking.mapUnavailable}
                  </div>
                }
              >
                <Suspense fallback={<Skeleton className="h-[200px] w-full" />}>
                  <ComplexMap
                    latitude={complex.latitude}
                    longitude={complex.longitude}
                    name={complex.name}
                    address={`${complex.address}, ${complex.city}`}
                  />
                </Suspense>
              </ErrorBoundary>
            ) : (
              <Skeleton className="h-[200px] w-full" />
            )}
            <a
              href={googleMapsSearchUrl(complex.latitude, complex.longitude)}
              target="_blank"
              rel="noopener noreferrer"
              className="bg-primary-500 text-text-inverse hover:bg-primary-600 flex items-center justify-center gap-2 px-4 py-2.5 text-xs font-semibold transition-colors"
            >
              <ExternalLink className="size-3.5" />
              {t.complex.viewOnGoogleMaps}
            </a>
          </div>
        </div>
      )}
    </div>
  );
}
