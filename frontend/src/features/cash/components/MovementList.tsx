import { ES_AR } from '@/shared/i18n/es_AR';
import { MovementRow } from './MovementRow';
import { BookingPaymentRow } from './BookingPaymentRow';
import { ledgerRows, type LedgerRow } from '../lib/movementLedger';
import type { CashMovement, CashSessionPayment } from '@/shared/types/api.types';

const t = ES_AR;

interface MovementListProps {
  /** Newest first — callers pass the API's own order (`cashSessionsGet` returns it that way). */
  movements: CashMovement[];
  /**
   * The payments taken during the session, newest first. Listed with the
   * movements because a cobro is money that came in: without it the list read
   * "no movements" right after the owner charged a booking.
   */
  payments?: CashSessionPayment[] | undefined;
  /** Omitted on a read-only view (a past, closed session's detail page). */
  onVoid?: ((movement: CashMovement) => void) | undefined;
}

type Entry =
  { kind: 'movement'; row: LedgerRow; at: string } | { kind: 'payment'; payment: CashSessionPayment; at: string };

/** Movements and payments in one list, newest first. */
function entries(movements: CashMovement[], payments: CashSessionPayment[]): Entry[] {
  const all: Entry[] = [
    ...ledgerRows(movements).map((row) => ({ kind: 'movement' as const, row, at: row.movement.created_at })),
    ...payments.map((payment) => ({ kind: 'payment' as const, payment, at: payment.created_at })),
  ];
  // A stable sort keeps each source's own order between equal instants.
  return all.sort((a, b) => Date.parse(b.at) - Date.parse(a.at));
}

export function MovementList({ movements, payments = [], onVoid }: MovementListProps) {
  const list = entries(movements, payments);

  return (
    // No card: the list sits on the page, under the green till card.
    <section>
      <h2 className="text-text-primary mb-1 text-base font-semibold">{t.cash.movementsTitle}</h2>
      {list.length === 0 ? (
        <p className="text-text-tertiary py-6 text-center text-sm">{t.cash.noMovements}</p>
      ) : (
        <div>
          {list.map((entry) =>
            entry.kind === 'movement' ? (
              <MovementRow key={entry.row.movement.id} row={entry.row} onVoid={onVoid} />
            ) : (
              <BookingPaymentRow key={entry.payment.id} payment={entry.payment} />
            ),
          )}
        </div>
      )}
    </section>
  );
}
