import { act } from '@testing-library/react';
import { vi } from 'vitest';

/** The visitor switching to the Mercado Pago app and back after `awayMs`: this tab never left. */
export function switchToAppAndBack(awayMs = 60_000) {
  const leftAt = Date.now();
  for (const state of ['hidden', 'visible']) {
    Object.defineProperty(document, 'visibilityState', { value: state, configurable: true });
    const clock = vi.spyOn(Date, 'now').mockReturnValue(state === 'hidden' ? leftAt : leftAt + awayMs);
    act(() => {
      document.dispatchEvent(new Event('visibilitychange'));
    });
    clock.mockRestore();
  }
  Reflect.deleteProperty(document, 'visibilityState');
}
