import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { makeSale, makeSaleBookingPayment } from '@/test/factories';
import { VoidSaleDialog } from './VoidSaleDialog';
import { useVoidSale } from '../../hooks/useVoidSale';

vi.mock('../../hooks/useVoidSale', () => ({ useVoidSale: vi.fn() }));

describe('VoidSaleDialog', () => {
  const mutate = vi.fn();

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(useVoidSale).mockReturnValue({ mutate, isPending: false } as unknown as ReturnType<typeof useVoidSale>);
  });

  it('renders nothing when no sale is targeted', () => {
    render(<VoidSaleDialog sale={null} onClose={vi.fn()} complexId="c1" sessionId="s1" />);
    expect(screen.queryByText('Anular venta')).not.toBeInTheDocument();
  });

  it('confirms with the sale id and an optional note', async () => {
    const user = userEvent.setup();
    const sale = makeSale({ id: 'sale1' });
    render(<VoidSaleDialog sale={sale} onClose={vi.fn()} complexId="c1" sessionId="s1" />);

    await user.type(screen.getByLabelText(/Nota/), 'producto roto');
    await user.click(screen.getByRole('button', { name: 'Anular' }));

    expect(mutate).toHaveBeenCalledWith({ saleId: 'sale1', note: 'producto roto' }, expect.anything());
  });

  it('tells the owner the booking will owe the balance again when the sale collected one', () => {
    const sale = makeSale({ booking_payments: [makeSaleBookingPayment()] });
    render(<VoidSaleDialog sale={sale} onClose={vi.fn()} complexId="c1" sessionId="s1" />);

    expect(screen.getByText(/el turno vuelve a deber ese saldo/)).toBeInTheDocument();
  });

  it('keeps the stock wording for a sale with no booking balances', () => {
    render(
      <VoidSaleDialog sale={makeSale({ booking_payments: [] })} onClose={vi.fn()} complexId="c1" sessionId="s1" />,
    );

    expect(screen.getByText(/restaurar el stock vendido/)).toBeInTheDocument();
    expect(screen.queryByText(/vuelve a deber/)).not.toBeInTheDocument();
  });

  it('cancels without calling mutate', async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    render(<VoidSaleDialog sale={makeSale()} onClose={onClose} complexId="c1" sessionId="s1" />);

    await user.click(screen.getByRole('button', { name: 'Volver' }));
    expect(mutate).not.toHaveBeenCalled();
    expect(onClose).toHaveBeenCalled();
  });

  it('confirms with the destructive variant', () => {
    render(<VoidSaleDialog sale={makeSale()} onClose={vi.fn()} complexId="c1" sessionId="s1" />);
    expect(screen.getByRole('button', { name: 'Anular' })).toHaveAttribute('data-variant', 'destructive');
  });
});
