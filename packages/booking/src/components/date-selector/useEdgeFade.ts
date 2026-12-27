import { useCallback, useEffect, useState, type RefObject } from 'react';

/** Which edges of a horizontal scroller have more content past them. */
export interface EdgeFade {
  start: boolean;
  end: boolean;
}

/** How wide the fade is at each edge. */
const FADE = '48px';
/** Sub-pixel scroll positions never land exactly on 0 or the end. */
const SLACK_PX = 2;

/**
 * Tracks which edges of a horizontal scroller hide content, so each can fade
 * out only while there is something past it: the strip opens with a fade on
 * the right, which reads as "swipe for more", and the left fades in once the
 * first days have scrolled away. It updates on scroll, when the scroller
 * resizes (the window turned) and when `contentKey` changes (more days loaded).
 */
export function useEdgeFade(ref: RefObject<HTMLElement | null>, contentKey?: unknown): EdgeFade {
  const [fade, setFade] = useState<EdgeFade>({ start: false, end: false });

  const measure = useCallback(() => {
    const el = ref.current;
    if (!el) return;
    const start = el.scrollLeft > SLACK_PX;
    const end = el.scrollLeft + el.clientWidth < el.scrollWidth - SLACK_PX;
    setFade((prev) => (prev.start === start && prev.end === end ? prev : { start, end }));
  }, [ref]);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    el.addEventListener('scroll', measure, { passive: true });
    const observer = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(measure);
    observer?.observe(el);
    return () => {
      el.removeEventListener('scroll', measure);
      observer?.disconnect();
    };
  }, [ref, measure]);

  useEffect(measure, [measure, contentKey]);

  return fade;
}

/** The CSS mask that fades the edges `fade` marks; none when neither does. */
export function edgeFadeMask(fade: EdgeFade): string | undefined {
  if (!fade.start && !fade.end) return undefined;
  const stops = [
    fade.start ? `transparent 0, #000 ${FADE}` : '#000 0',
    fade.end ? `#000 calc(100% - ${FADE}), transparent 100%` : '#000 100%',
  ];
  return `linear-gradient(to right, ${stops.join(', ')})`;
}
