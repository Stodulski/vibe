/**
 * The booking entries as the storefront mounts them: each one with the storefront's error
 * reporter in its config.
 *
 * The reporter is a function, and Astro serializes island props to JSON, which drops
 * functions (a `reportError` in storefrontBookingConfig would reach the browser as null).
 * So the pages pass the serializable config and these wrappers, which run in the browser
 * too, add the reporter there.
 */
import { useMemo, type ComponentType } from 'react';
import type { BookingConfig } from '@vibe/booking/config';
import { BookCancelEntry } from '@vibe/booking/book-cancel';
import { BookConfirmEntry } from '@vibe/booking/book-confirm';
import { BookSuccessEntry } from '@vibe/booking/book-success';
import { ComplexPageEntry } from '@vibe/booking/complex-page';
import { EventPageEntry } from '@vibe/booking/event-page';
import { PaymentFailedEntry } from '@vibe/booking/payment-failed';
import { TournamentPageEntry } from '@vibe/booking/tournament-page';
import { TournamentSignUpEntry } from '@vibe/booking/tournament-signup';
import { reportStorefrontError, startStorefrontReporting } from '../../lib/error-reporting/storefront.ts';

// Listen for unhandled errors as soon as an island's module runs, before it hydrates.
startStorefrontReporting();

function withReporting<P extends { config: BookingConfig }>(Entry: ComponentType<P>, name: string) {
  function StorefrontEntry(props: P) {
    const config = useMemo(() => ({ ...props.config, reportError: reportStorefrontError }), [props.config]);
    return <Entry {...props} config={config} />;
  }
  StorefrontEntry.displayName = `Storefront(${name})`;
  return StorefrontEntry;
}

export const StorefrontBookCancel = withReporting(BookCancelEntry, 'BookCancelEntry');
export const StorefrontBookConfirm = withReporting(BookConfirmEntry, 'BookConfirmEntry');
export const StorefrontBookSuccess = withReporting(BookSuccessEntry, 'BookSuccessEntry');
export const StorefrontComplexPage = withReporting(ComplexPageEntry, 'ComplexPageEntry');
export const StorefrontEventPage = withReporting(EventPageEntry, 'EventPageEntry');
export const StorefrontPaymentFailed = withReporting(PaymentFailedEntry, 'PaymentFailedEntry');
export const StorefrontTournamentPage = withReporting(TournamentPageEntry, 'TournamentPageEntry');
export const StorefrontTournamentSignUp = withReporting(TournamentSignUpEntry, 'TournamentSignUpEntry');
