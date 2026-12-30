import { describe, it, expect, vi } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeProduct } from '@/test/factories';
import { SellUnconfirmedNotice } from './SellUnconfirmedNotice';
import { SellMobileCartBar } from './SellMobileCartBar';
import { SellCart } from './SellCart';

const t = ES_AR;

const sale = () => ({
  itemCount: 2,
  method: 'cash' as const,
  products: [],
  balances: [],
  isRetrying: false,
  onRetry: vi.fn(),
  onDiscard: vi.fn(),
});

describe('SellUnconfirmedNotice', () => {
  it('discards only after the confirmation, never on the first press', async () => {
    const user = userEvent.setup();
    const kept = sale();
    render(<SellUnconfirmedNotice sale={kept} catalog={[]} />);

    await user.click(screen.getByRole('button', { name: t.cash.unconfirmedSaleDiscard }));
    expect(kept.onDiscard).not.toHaveBeenCalled();
    await user.click(
      within(screen.getByRole('alertdialog')).getByRole('button', { name: t.cash.unconfirmedSaleDiscardConfirm }),
    );

    expect(kept.onDiscard).toHaveBeenCalledTimes(1);
  });

  it('cannot retry or discard again while a retry runs', () => {
    render(<SellUnconfirmedNotice sale={{ ...sale(), isRetrying: true }} catalog={[]} />);

    expect(screen.getByRole('button', { name: t.cash.unconfirmedSaleRetry })).toBeDisabled();
    expect(screen.getByRole('button', { name: t.cash.unconfirmedSaleDiscard })).toBeDisabled();
  });
});

describe('the cart with an unconfirmed sale', () => {
  it('disables "Cobrar" even with lines on the cart', () => {
    render(
      <SellCart
        lines={[]}
        balanceLines={[{ bookingId: 'b1', courtName: 'Cancha 2', startTime: '19:00', clientName: 'Ana', amount: 100 }]}
        products={[]}
        total={100}
        method="cash"
        onMethodChange={vi.fn()}
        note=""
        onNoteChange={vi.fn()}
        lineErrors={{}}
        onIncrement={vi.fn()}
        onDecrement={vi.fn()}
        onRemove={vi.fn()}
        onRemoveBalance={vi.fn()}
        onCharge={vi.fn()}
        isCharging={false}
        cartLimitReached={false}
        balanceChangedNotice={false}
        unconfirmed={sale()}
      />,
    );

    expect(screen.getByRole('button', { name: new RegExp(`^${t.cash.cartChargeActionPrefix}`) })).toBeDisabled();
  });

  it('keeps the mobile cart reachable when it is empty', () => {
    render(<SellMobileCartBar itemCount={0} total={0} needsAttention onOpenCart={vi.fn()} />);

    expect(screen.getByRole('button')).toBeEnabled();
  });
});

describe('what the unconfirmed sale holds', () => {
  it('names each product with its quantity, the booking and the method', () => {
    render(
      <SellUnconfirmedNotice
        sale={{
          ...sale(),
          method: 'transfer',
          products: [{ productId: 'p1', quantity: 2 }],
          balances: [{ bookingId: 'b1', courtName: 'Cancha 2', startTime: '19:00', clientName: 'Ana', amount: 100 }],
        }}
        catalog={[makeProduct({ id: 'p1', name: 'Agua' })]}
      />,
    );

    expect(screen.getByText('2 × Agua')).toBeInTheDocument();
    expect(screen.getByText(/Cancha 2.*Ana/)).toBeInTheDocument();
    expect(screen.getByText(new RegExp(t.bookings.paymentMethods.transfer))).toBeInTheDocument();
  });
});
