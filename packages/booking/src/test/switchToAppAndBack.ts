import { act } from '@testing-library/react';

/** The visitor switching to the Mercado Pago app and back: this tab never left. */
export function switchToAppAndBack() {
  for (const state of ['hidden', 'visible']) {
    Object.defineProperty(document, 'visibilityState', { value: state, configurable: true });
    act(() => {
      document.dispatchEvent(new Event('visibilitychange'));
    });
  }
  Reflect.deleteProperty(document, 'visibilityState');
}
