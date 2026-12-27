import { useEffect, type RefObject } from 'react';

/** Under this many pixels from an edge, that edge counts as reached. */
const EDGE_SLACK_PX = 2;

export type EdgeFade = 'none' | 'start' | 'end' | 'both';

/** Which edges of a horizontal scroller still hide content. */
export function edgeFadeFor(scrollLeft: number, scrollWidth: number, clientWidth: number): EdgeFade {
  const before = scrollLeft > EDGE_SLACK_PX;
  const after = scrollLeft + clientWidth < scrollWidth - EDGE_SLACK_PX;
  if (before && after) return 'both';
  if (before) return 'start';
  if (after) return 'end';
  return 'none';
}

/**
 * Fades the edges of a horizontal slider where more content hides, so a card cut by
 * the edge reads as "keep scrolling" instead of a broken layout. Sets `data-fade`
 * on the element; the `.edge-fade` class in `@vibe/ui` base.css draws the mask.
 * Updates on scroll and when the slider or its content changes size.
 */
export function useEdgeFade(ref: RefObject<HTMLElement | null>, enabled = true) {
  useEffect(() => {
    const el = ref.current;
    if (!el || !enabled) return;
    const update = () => {
      el.dataset.fade = edgeFadeFor(el.scrollLeft, el.scrollWidth, el.clientWidth);
    };
    update();
    el.addEventListener('scroll', update, { passive: true });
    const observer = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(update);
    observer?.observe(el);
    for (const child of Array.from(el.children)) observer?.observe(child);
    const mutations = new MutationObserver(update);
    mutations.observe(el, { childList: true, subtree: true });
    return () => {
      el.removeEventListener('scroll', update);
      observer?.disconnect();
      mutations.disconnect();
    };
  }, [ref, enabled]);
}
