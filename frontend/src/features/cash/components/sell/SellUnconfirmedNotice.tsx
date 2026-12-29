import { useState } from 'react';
import { AlertTriangle } from 'lucide-react';
import { Button } from '@/shared/components/ui/button';
import { LoadingButton } from '@/shared/components/common/LoadingButton';
import { ConfirmDialog } from '@/shared/components/common/ConfirmDialog';
import { ES_AR } from '@/shared/i18n/es_AR';
import type { CounterPaymentMethod } from '@/shared/lib/paymentMethods';
import { bookingBalanceLabel, type BalanceLine } from '../../lib/balanceCart';
import type { CartLine } from '../../lib/cart';
import type { Product } from '@/shared/types/api.types';

const t = ES_AR;

export interface UnconfirmedSale {
  /** Units of product plus booking balances in the stored request. */
  itemCount: number;
  method: CounterPaymentMethod;
  products: CartLine[];
  balances: BalanceLine[];
  isRetrying: boolean;
  onRetry: () => void;
  onDiscard: () => void;
}

/** The kept sale in the cart: retry it as sent, or discard it after checking the shift's sales. */
export function SellUnconfirmedNotice({ sale, catalog }: { sale: UnconfirmedSale; catalog: Product[] }) {
  const [confirming, setConfirming] = useState(false);
  const itemsLabel = sale.itemCount === 1 ? t.cash.unconfirmedSaleItemsOne : t.cash.unconfirmedSaleItemsMany;

  return (
    <div
      role="alert"
      className="border-warning-border bg-warning-bg text-warning-text mb-2 shrink-0 rounded-xl border px-3.5 py-2.5 text-sm"
    >
      <p className="flex items-start gap-2 font-medium">
        <AlertTriangle className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
        <span>{`${t.cash.unconfirmedSaleTitle} (${String(sale.itemCount)} ${itemsLabel})`}</span>
      </p>
      {/* Scrolls on its own so a long sale never pushes the actions off a small sheet. */}
      <ul className="mt-1 max-h-20 overflow-y-auto text-xs break-words">
        {sale.products.map((line) => (
          <li key={line.productId}>
            {`${String(line.quantity)} × ${
              catalog.find((product) => product.id === line.productId)?.name ?? t.cash.unconfirmedSaleUnknownProduct
            }`}
          </li>
        ))}
        {sale.balances.map((line) => (
          <li key={line.bookingId}>{bookingBalanceLabel(line.courtName, line.startTime, line.clientName)}</li>
        ))}
      </ul>
      <p className="mt-1 text-xs">{`${t.cash.movementMethod}: ${t.bookings.paymentMethods[sale.method]}`}</p>
      <p className="mt-1 text-xs">{t.cash.unconfirmedSaleBlocked}</p>
      <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
        <LoadingButton type="button" variant="outline" size="sm" loading={sale.isRetrying} onClick={sale.onRetry}>
          {t.cash.unconfirmedSaleRetry}
        </LoadingButton>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          disabled={sale.isRetrying}
          onClick={() => {
            setConfirming(true);
          }}
        >
          {t.cash.unconfirmedSaleDiscard}
        </Button>
      </div>
      <ConfirmDialog
        open={confirming}
        onClose={() => {
          setConfirming(false);
        }}
        onConfirm={sale.onDiscard}
        title={t.cash.unconfirmedSaleDiscardTitle}
        description={t.cash.unconfirmedSaleDiscardDescription}
        confirmLabel={t.cash.unconfirmedSaleDiscardConfirm}
        variant="destructive"
      />
    </div>
  );
}
