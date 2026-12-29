import { describe, it, expect, vi } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { StaleDataNotice } from './StaleDataNotice';

describe('StaleDataNotice', () => {
  it('blocks a second retry while one is running, and allows another once it settles', async () => {
    const user = userEvent.setup();
    let settle: () => void = () => undefined;
    const onRetry = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          settle = resolve;
        }),
    );
    render(<StaleDataNotice onRetry={onRetry} />);
    const button = screen.getByRole('button', { name: 'Reintentar' });

    await user.click(button);
    await user.click(button);
    expect(onRetry).toHaveBeenCalledTimes(1);
    expect(button).toHaveAttribute('aria-busy', 'true');

    act(() => {
      settle();
    });
    await user.click(button);
    expect(onRetry).toHaveBeenCalledTimes(2);
  });
});
