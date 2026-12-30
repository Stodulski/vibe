import { vi } from 'vitest';

/**
 * happy-dom runs no CSS animations, so Radix unmounts closing content at once.
 * This reports a different animation name per `data-state`, which keeps the
 * content mounted, as a real browser does until the exit animation ends.
 */
export function holdExitAnimations() {
  const real = window.getComputedStyle.bind(window);
  return vi.spyOn(window, 'getComputedStyle').mockImplementation((element, pseudo) => {
    const style = real(element, pseudo);
    return new Proxy(style, {
      get(target, property) {
        if (property === 'animationName') return element.getAttribute('data-state') === 'closed' ? 'exit' : 'enter';
        const value: unknown = Reflect.get(target, property, target);
        return typeof value === 'function' ? (value.bind(target) as unknown) : value;
      },
    });
  });
}
