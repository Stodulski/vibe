/** True when the visitor asked for less motion: CSS covers its own animations, scripted ones ask here. */
export function prefersReducedMotion(): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}
