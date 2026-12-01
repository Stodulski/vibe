import { Badge } from '@/shared/components/ui/badge';
import { ES_AR } from '@/shared/i18n/es_AR';
import { cn, formatInstantTime, formatPrice } from '@/shared/lib/utils';
import { MOVEMENT_ROW_CLASS } from './cashLayout';
import type { CashSessionPayment } from '@/shared/types/api.types';

const t = ES_AR;

/** "Pedro - Cancha 1 20:00", leaving out whatever the payment does not have. */
function paidFor(payment: CashSessionPayment): string {
  const court = [payment.court_name, payment.starts_at ? formatInstantTime(payment.starts_at) : '']
    .filter(Boolean)
    .join(' ');
  return [payment.client_name, court].filter(Boolean).join(' - ');
}

/**
 * One payment taken during the session, laid out like a movement row: who
 * paid and for what, how and when, and the amount. Only a cash payment is in
 * the drawer, so only cash reads as income; the others are shown muted.
 */
export function BookingPaymentRow({ payment }: { payment: CashSessionPayment }) {
  const refunded = payment.status === 'refunded';
  // A voided payment was reversed from the till: it is listed, but it is in no total.
  const voided = payment.status === 'voided';
  const inDrawer = payment.method === 'cash' && !refunded && !voided;
  const detail = paidFor(payment);

  return (
    <div className={MOVEMENT_ROW_CLASS}>
      <div className="min-w-0 space-y-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-text-primary text-sm font-semibold">
            {payment.court_name ? t.cash.bookingPaymentRowTitle : t.cash.otherPaymentRowTitle}
          </span>
          {refunded && <Badge variant="outline">{t.cash.paymentRefundedBadge}</Badge>}
          {voided && <Badge variant="outline">{t.cash.voidedBadge}</Badge>}
        </div>
        {detail && <p className="text-text-secondary text-xs">{detail}</p>}
        <p className="text-text-secondary text-xs">
          {t.bookings.paymentMethods[payment.method]} - {formatInstantTime(payment.created_at)}
        </p>
      </div>
      <span
        className={cn(
          'shrink-0 text-sm font-semibold whitespace-nowrap tabular-nums',
          refunded || voided
            ? 'text-text-tertiary line-through'
            : inDrawer
              ? 'text-success-text'
              : 'text-text-secondary',
        )}
      >
        +{formatPrice(payment.amount)}
      </span>
    </div>
  );
}
