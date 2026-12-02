import { useRef } from 'react';
import { describe, it, expect } from 'vitest';
import { act, render } from '@testing-library/react';
import { useEdgeFade, edgeFadeMask } from './useEdgeFade';

function Strip() {
  const ref = useRef<HTMLDivElement>(null);
  const fade = useEdgeFade(ref);
  return <div ref={ref} data-testid="strip" data-start={fade.start} data-end={fade.end} />;
}

/** jsdom has no layout: give the strip a width, a content width and a scroll position. */
function layout(el: HTMLElement, { scrollLeft, clientWidth = 300, scrollWidth = 900 }: { scrollLeft: number; clientWidth?: number; scrollWidth?: number }) {
  Object.defineProperty(el, 'clientWidth', { value: clientWidth, configurable: true });
  Object.defineProperty(el, 'scrollWidth', { value: scrollWidth, configurable: true });
  el.scrollLeft = scrollLeft;
  act(() => {
    el.dispatchEvent(new Event('scroll'));
  });
}

describe('useEdgeFade', () => {
  it('fades only the end while the strip is at its start', () => {
    const { getByTestId } = render(<Strip />);
    const strip = getByTestId('strip');
    layout(strip, { scrollLeft: 0 });
    expect(strip.dataset.start).toBe('false');
    expect(strip.dataset.end).toBe('true');
  });

  it('fades both edges in the middle, and only the start at the end', () => {
    const { getByTestId } = render(<Strip />);
    const strip = getByTestId('strip');
    layout(strip, { scrollLeft: 300 });
    expect([strip.dataset.start, strip.dataset.end]).toEqual(['true', 'true']);
    layout(strip, { scrollLeft: 600 });
    expect([strip.dataset.start, strip.dataset.end]).toEqual(['true', 'false']);
  });

  it('fades neither edge when everything fits', () => {
    const { getByTestId } = render(<Strip />);
    const strip = getByTestId('strip');
    layout(strip, { scrollLeft: 0, scrollWidth: 300 });
    expect([strip.dataset.start, strip.dataset.end]).toEqual(['false', 'false']);
  });
});

describe('edgeFadeMask', () => {
  it('is no mask without a fade, and a transparent edge only where one fades', () => {
    expect(edgeFadeMask({ start: false, end: false })).toBeUndefined();
    expect(edgeFadeMask({ start: false, end: true })).toBe(
      'linear-gradient(to right, #000 0, #000 calc(100% - 48px), transparent 100%)',
    );
    expect(edgeFadeMask({ start: true, end: true })).toBe(
      'linear-gradient(to right, transparent 0, #000 48px, #000 calc(100% - 48px), transparent 100%)',
    );
  });
});
