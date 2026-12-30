import { describe, it, expect, vi, afterEach } from 'vitest';
import { useState } from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ConfirmPaymentModal } from './ConfirmPaymentModal';
import { makeBooking } from '@/test/factories';
import { holdExitAnimations } from '@/shared/lib/exitAnimation-test-helpers';

const booking = makeBooking({ price: 1500000, deposit_amount: 0, collection_status: 'unpaid' });

/** Closes on confirm, as the real caller does once the payment succeeds. */
function Harness({ onConfirm }: { onConfirm: () => void }) {
  const [open, setOpen] = useState(true);
  return (
    <ConfirmPaymentModal
      open={open}
      onClose={() => {
        setOpen(false);
      }}
      onConfirm={() => {
        onConfirm();
        setOpen(false);
      }}
      booking={booking}
      isLoading={false}
    />
  );
}

describe('ConfirmPaymentModal while closing', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('sends no second payment from a click or Enter before the exit ends', async () => {
    holdExitAnimations();
    const user = userEvent.setup();
    const onConfirm = vi.fn();
    render(<Harness onConfirm={onConfirm} />);
    const submit = screen.getByRole('button', { name: /confirmar pago/i });

    await user.click(submit);
    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(screen.getByRole('dialog')).toHaveAttribute('data-state', 'closed');

    await user.click(submit);
    submit.focus();
    await user.keyboard('{Enter}');
    await user.keyboard(' ');
    expect(submit).toBeInTheDocument();
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });
});
