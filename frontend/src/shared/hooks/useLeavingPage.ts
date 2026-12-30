import { useEffect, useState, type MouseEvent } from 'react';

/**
 * Pending state for a link that takes the whole page somewhere else, which can
 * take seconds with nothing on screen moving. A click that opens another tab or
 * window leaves this page as it is, so it shows nothing.
 */
export function useLeavingPage() {
  const [leaving, setLeaving] = useState(false);

  // Coming back with the browser's back button restores this page as it was left.
  useEffect(() => {
    const reset = (event: PageTransitionEvent) => {
      if (event.persisted) setLeaving(false);
    };
    window.addEventListener('pageshow', reset);
    return () => {
      window.removeEventListener('pageshow', reset);
    };
  }, []);

  const onLeaveClick = (event: MouseEvent<HTMLAnchorElement>) => {
    const modified = event.metaKey || event.ctrlKey || event.shiftKey || event.altKey;
    const newTab = event.currentTarget.target === '_blank';
    if (event.defaultPrevented || event.button !== 0 || modified || newTab) return;
    setLeaving(true);
  };

  return { leaving, onLeaveClick };
}
