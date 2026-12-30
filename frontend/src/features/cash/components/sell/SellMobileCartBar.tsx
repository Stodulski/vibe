import { Button } from '@/shared/components/ui/button';
import { formatPrice } from '@/shared/lib/utils';
import { ES_AR } from '@/shared/i18n/es_AR';

const t = ES_AR;

interface SellMobileCartBarProps {
  /** Products (by quantity) plus booking balances on the cart. */
  itemCount: number;
  total: number;
  /** An unconfirmed sale waits in the cart, which must open even when empty. */
  needsAttention?: boolean;
  onOpenCart: () => void;
}

/** Sticky bottom bar — the cart's mobile collapsed form (`odd/tasks/pos-cashbox.md` T5b). Hidden with an empty cart and nothing to resolve. */
export function SellMobileCartBar({ itemCount, total, needsAttention = false, onOpenCart }: SellMobileCartBarProps) {
  if (itemCount === 0 && !needsAttention) return null;

  return (
    <div className="border-border-subtle bg-bg-elevated animate-in slide-in-from-bottom fixed inset-x-0 bottom-0 z-30 border-t px-4 py-3 duration-200 lg:hidden">
      <Button
        type="button"
        className="flex h-12 w-full items-center justify-between px-4 text-base"
        onClick={onOpenCart}
      >
        <span>{`${t.cash.cartViewAction} (${String(itemCount)})`}</span>
        <span className="score-text font-bold">{formatPrice(total)}</span>
      </Button>
    </div>
  );
}
