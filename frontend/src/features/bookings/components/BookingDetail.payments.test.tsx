import { describe, it, expect, vi } from 'vitest';
import { renderWithProviders, screen } from '@/test/test-utils';
import { makeBooking } from '@/test/factories';
import { BookingDetail } from './BookingDetail';
import type { Booking, Payment } from '@/shared/types/api.types';

vi.mock('../api/bookings.api', () => ({ bookingsApi: { getById: vi.fn() } }));

function payment(overrides: Partial<Payment>): Payment {
  return {
    id: 'p1',
    booking_id: 'b1',
    complex_id: 'c1',
    amount: 100000,
    service_fee: 0,
    method: 'cash',
    status: 'deposit_paid',
    refund_amount: 0,
    created_at: '2026-11-29T20:22:00Z',
    updated_at: '2026-11-29T20:22:00Z',
    ...overrides,
  };
}

async function renderDetail(booking: Booking, payments: Payment[]) {
  const { bookingsApi } = await import('../api/bookings.api');
  vi.mocked(bookingsApi.getById).mockResolvedValue({ booking, payments });
  renderWithProviders(
    <BookingDetail
      open
      onClose={vi.fn()}
      booking={booking}
      complexId="c1"
      onCancel={vi.fn()}
      onConfirmPayment={vi.fn()}
      onNoShow={vi.fn()}
      onAttended={vi.fn()}
      onManualRefund={vi.fn()}
    />,
  );
}

describe('BookingDetail payments', () => {
  // A counter balance the owner voided is not money the booking holds: it must not
  // read as a payment beside the deposit that is still in.
  it('does not list a voided payment as money the booking holds', async () => {
    const booking = makeBooking({ price: 350000, deposit_amount: 100000, collection_status: 'deposit_paid' });
    await renderDetail(booking, [
      payment({ id: 'deposit', amount: 100000, status: 'deposit_paid' }),
      payment({ id: 'balance', amount: 250000, status: 'voided', created_at: '2026-11-29T22:00:00Z' }),
    ]);

    expect((await screen.findAllByText(/\$1\.000/)).length).toBeGreaterThan(0);
    expect(screen.queryByText(/\$2\.500/)).not.toBeInTheDocument();
  });
});
