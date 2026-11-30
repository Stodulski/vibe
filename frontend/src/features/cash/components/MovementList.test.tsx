import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { makeCashMovement } from '@/test/factories';
import { MovementList } from './MovementList';
import { MovementRow } from './MovementRow';
import type { CashSessionPayment } from '@/shared/types/api.types';

describe('MovementList', () => {
  it('shows the empty state when there are no movements', () => {
    render(<MovementList movements={[]} onVoid={vi.fn()} />);
    expect(screen.getByText('Todavía no hay movimientos en esta caja')).toBeInTheDocument();
  });

  it('renders every movement, in the given order', () => {
    const movements = [
      makeCashMovement({ id: 'm2', category: 'salaries' }),
      makeCashMovement({ id: 'm1', category: 'supplies' }),
    ];
    render(<MovementList movements={movements} onVoid={vi.fn()} />);
    expect(screen.getByText('Sueldos')).toBeInTheDocument();
    expect(screen.getByText('Insumos')).toBeInTheDocument();
  });

  it('shows Anular on an ordinary, unrelated movement when onVoid is given', () => {
    const movements = [makeCashMovement({ id: 'm1' })];
    render(<MovementList movements={movements} onVoid={vi.fn()} />);
    expect(screen.getByRole('button', { name: 'Anular' })).toBeInTheDocument();
  });

  it('hides Anular entirely on a read-only view (no onVoid)', () => {
    const movements = [makeCashMovement({ id: 'm1' })];
    render(<MovementList movements={movements} />);
    expect(screen.queryByRole('button', { name: 'Anular' })).not.toBeInTheDocument();
  });

  it('hides Anular on both rows once one has voided the other — the original is voided, the void cannot be voided', () => {
    const movements = [
      makeCashMovement({ id: 'm1', kind: 'expense', category: 'supplies' }),
      makeCashMovement({ id: 'm2', kind: 'income', category: 'other_income', voids_movement_id: 'm1' }),
    ];
    render(<MovementList movements={movements} onVoid={vi.fn()} />);
    expect(screen.queryByRole('button', { name: 'Anular' })).not.toBeInTheDocument();
  });

  it('shows a voided movement as one row with its reason, instead of a separate reversing row', () => {
    const movements = [
      makeCashMovement({
        id: 'm2',
        kind: 'income',
        category: 'other_income',
        voids_movement_id: 'm1',
        note: 'Mal cargado',
      }),
      makeCashMovement({ id: 'm1', kind: 'expense', category: 'supplies', amount: 50000 }),
    ];
    render(<MovementList movements={movements} onVoid={vi.fn()} />);
    expect(screen.getByText('Insumos')).toBeInTheDocument();
    expect(screen.getByText('Anulado')).toBeInTheDocument();
    expect(screen.getByText('Mal cargado')).toBeInTheDocument();
    expect(screen.getByText('-$500')).toBeInTheDocument();
    expect(screen.queryByText('Otros ingresos')).not.toBeInTheDocument();
    expect(screen.queryByText(/Anulación de/)).not.toBeInTheDocument();
  });

  it('calls onVoid with the movement when Anular is clicked', () => {
    const onVoid = vi.fn();
    const movement = makeCashMovement({ id: 'm1' });
    render(<MovementList movements={[movement]} onVoid={onVoid} />);
    screen.getByRole('button', { name: 'Anular' }).click();
    expect(onVoid).toHaveBeenCalledWith(movement);
  });
});

// System categories (pos-cashbox products/sales delivery): the backend
// writes these on POS sales/restocks, never through the manual movement
// form. A session with one POS sale used to fail to render at all because
// the schema didn't know these values (see cash.schema.test.ts).
describe('MovementList — system categories (sale, restock)', () => {
  it('renders a sale income with the Venta label and no Anular action (backend refuses a manual void with 409)', () => {
    const movements = [makeCashMovement({ id: 's1', kind: 'income', category: 'sale' })];
    render(<MovementList movements={movements} onVoid={vi.fn()} />);
    expect(screen.getByText('Venta')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Anular' })).not.toBeInTheDocument();
  });

  it('renders a restock expense with the Reposición label and offers Anular (the backend allows a manual void)', () => {
    const movements = [makeCashMovement({ id: 'r1', kind: 'expense', category: 'restock' })];
    render(<MovementList movements={movements} onVoid={vi.fn()} />);
    expect(screen.getByText('Reposición')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Anular' })).toBeInTheDocument();
  });
});

describe('MovementRow — void eligibility in isolation', () => {
  it('never offers Anular on a row that is itself a void, even without its original present', () => {
    const voidRow = makeCashMovement({ id: 'm2', voids_movement_id: 'm1' });
    render(<MovementRow row={{ movement: voidRow, voidedBy: undefined }} onVoid={vi.fn()} />);
    expect(screen.queryByRole('button', { name: 'Anular' })).not.toBeInTheDocument();
  });

  it('falls back to "Anulación de un movimiento" when the void\'s original is not in the given ledger', () => {
    const voidRow = makeCashMovement({ id: 'm2', voids_movement_id: 'm1' });
    render(<MovementRow row={{ movement: voidRow, voidedBy: undefined }} onVoid={vi.fn()} />);
    expect(screen.getByText(/Anulación de un movimiento/)).toBeInTheDocument();
  });
});

const payment: CashSessionPayment = {
  id: 'p1',
  created_at: '2026-11-29T20:22:00Z',
  method: 'cash',
  amount: 4200000,
  status: 'fully_paid',
  client_name: 'Pedro',
  court_name: 'Cancha 1',
  starts_at: '2026-11-29T23:00:00Z',
};

describe('MovementList: booking payments', () => {
  // Charging a booking used to leave the list saying there were no movements.
  it('lists a booking payment with who paid, for which court and time, and the amount', () => {
    render(<MovementList movements={[]} payments={[payment]} onVoid={vi.fn()} />);

    expect(screen.queryByText('Todavía no hay movimientos en esta caja')).not.toBeInTheDocument();
    expect(screen.getByText('Cobro de reserva')).toBeInTheDocument();
    expect(screen.getByText('Pedro · Cancha 1 20:00')).toBeInTheDocument();
    expect(screen.getByText('Efectivo · 17:22')).toBeInTheDocument();
    expect(screen.getByText('+$42.000')).toBeInTheDocument();
  });

  // A voided counter payment stays in the list so the till explains itself, but it
  // is struck through, badged and not styled as income.
  it('shows a voided payment struck through with an "Anulado" badge, and not as income', () => {
    render(<MovementList movements={[]} payments={[{ ...payment, status: 'voided' }]} onVoid={vi.fn()} />);

    expect(screen.getByText('Anulado')).toBeInTheDocument();
    const amount = screen.getByText('+$42.000');
    expect(amount).toHaveClass('line-through');
    expect(amount).not.toHaveClass('text-success-text');
  });

  it('shows a live cash payment as income, without the voided badge', () => {
    render(<MovementList movements={[]} payments={[payment]} onVoid={vi.fn()} />);

    expect(screen.queryByText('Anulado')).not.toBeInTheDocument();
    const amount = screen.getByText('+$42.000');
    expect(amount).toHaveClass('text-success-text');
    expect(amount).not.toHaveClass('line-through');
  });

  it('interleaves payments and movements, newest first', () => {
    const movements = [makeCashMovement({ id: 'm1', category: 'supplies', created_at: '2026-11-29T20:23:00Z' })];
    const older = { ...payment, id: 'p0', client_name: 'Ana', created_at: '2026-11-29T20:10:00Z' };

    render(<MovementList movements={movements} payments={[payment, older]} onVoid={vi.fn()} />);

    const titles = screen.getAllByText(/^(Insumos|Cobro de reserva)$/).map((el) => el.textContent);
    expect(titles).toEqual(['Insumos', 'Cobro de reserva', 'Cobro de reserva']);
    const who = screen.getAllByText(/Cancha 1/).map((el) => el.textContent);
    expect(who).toEqual(['Pedro · Cancha 1 20:00', 'Ana · Cancha 1 20:00']);
  });
});
