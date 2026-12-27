import { BOOKING_MESSAGES } from '../../messages';

const t = BOOKING_MESSAGES;

/**
 * What a complex shows in place of the booking flow while it cannot take
 * bookings online (no Mercado Pago connected).
 *
 * It says so and offers no way around it: no phone, no WhatsApp. The page is
 * where players book, so it does not send them to the club instead (owner
 * decision, 2026-12-02). The courts, hours and services still follow below.
 *
 * `data-nosnippet`: whether the complex takes online payments changes, so
 * search engines must not quote this panel as the page's description.
 */
export function OfflineBookingPanel() {
  return (
    <section
      data-nosnippet
      className="lg:border-border-subtle lg:bg-bg-subtle flex flex-col items-start gap-2 py-10 text-left lg:rounded-2xl lg:border lg:px-6"
    >
      <h2 className="text-text-primary text-lg font-semibold">{t.publicBooking.offlineTitle}</h2>
      <p className="text-text-secondary max-w-sm text-sm">{t.publicBooking.offlineDescription}</p>
    </section>
  );
}
