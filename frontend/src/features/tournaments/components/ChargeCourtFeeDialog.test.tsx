import { describe, it, expect, vi, afterEach } from 'vitest';
import { useState } from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ChargeCourtFeeDialog } from './ChargeCourtFeeDialog';
import { useChargeCourtFee } from '../hooks/useTournamentChanges';
import { holdExitAnimations } from '@/shared/lib/exitAnimation-test-helpers';

vi.mock('../hooks/useTournamentChanges', () => ({ useChargeCourtFee: vi.fn() }));

const target = { matchId: 'm1', side: 1 as const };

function Harness() {
  const [open, setOpen] = useState(true);
  return (
    <ChargeCourtFeeDialog
      open={open}
      onClose={() => {
        setOpen(false);
      }}
      complexId="c1"
      tournamentId="t1"
      target={open ? target : null}
      pairName="Ana / Beto"
      amount={500000}
    />
  );
}

describe('ChargeCourtFeeDialog while closing', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('charges once: a click or Enter after success, before the exit ends, sends nothing', async () => {
    holdExitAnimations();
    const mutate = vi.fn((_input: unknown, options: { onSuccess: () => void }) => {
      options.onSuccess();
    });
    vi.mocked(useChargeCourtFee).mockReturnValue({ mutate, isPending: false } as unknown as ReturnType<
      typeof useChargeCourtFee
    >);
    const user = userEvent.setup();
    render(<Harness />);
    const submit = screen.getByRole('button', { name: /cobrar/i });

    await user.click(submit);
    expect(mutate).toHaveBeenCalledTimes(1);
    expect(screen.getByRole('dialog')).toHaveAttribute('data-state', 'closed');

    await user.click(submit);
    submit.focus();
    await user.keyboard('{Enter}');
    await user.keyboard(' ');
    expect(submit).toBeInTheDocument();
    expect(mutate).toHaveBeenCalledTimes(1);
  });
});
