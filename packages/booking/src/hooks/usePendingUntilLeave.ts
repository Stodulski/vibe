import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { navigateTo } from '../lib/navigation';
import { spotStatusPath } from '../lib/releaseTime';

/**
 * How long the tab stays hidden, or shown again and still here, before it counts
 * as a return. A glance at another app while the checkout loads is neither.
 */
const AWAY_MS = 6_000;

/**
 * Calls `onReturn` once when this page shows again after sending the visitor
 * away: the browser's back restores it from the back/forward cache, or
 * MercadoPago's app took the payment and the visitor switched back to this tab,
 * which never left. `null` while there is nowhere to come back from.
 */
function useReturnToPage(onReturn: (() => void) | null) {
  useEffect(() => {
    if (!onReturn) return;
    let hiddenAt: number | null = null;
    let settling: ReturnType<typeof setTimeout> | undefined;
    let done = false;
    const back = () => {
      if (done) return;
      done = true;
      onReturn();
    };
    const onPageShow = (event: PageTransitionEvent) => {
      if (event.persisted) back();
    };
    const onVisibilityChange = () => {
      clearTimeout(settling);
      if (document.visibilityState === 'hidden') hiddenAt = Date.now();
      else if (hiddenAt === null) return;
      else if (Date.now() - hiddenAt >= AWAY_MS) back();
      else settling = setTimeout(back, AWAY_MS);
    };
    window.addEventListener('pageshow', onPageShow);
    document.addEventListener('visibilitychange', onVisibilityChange);
    return () => {
      clearTimeout(settling);
      window.removeEventListener('pageshow', onPageShow);
      document.removeEventListener('visibilitychange', onVisibilityChange);
    };
  }, [onReturn]);
}

/**
 * Once a checkout was opened (`outcomePath` set), coming back moves to the page
 * that reads what really happened: paid, processing, expired or not yet paid.
 * The payment link is never opened again from the form: it may take a second
 * payment. A full path with the spot's or booking's credential.
 */
export function useReturnFromCheckout(outcomePath: string | null) {
  const showOutcome = useMemo(() => {
    if (outcomePath === null) return null;
    return () => {
      navigateTo(outcomePath, { replace: true });
    };
  }, [outcomePath]);
  useReturnToPage(showOutcome);
}

/**
 * The same for a sign-up, whose page after the checkout is its own `pagePath`
 * read with the spot's token. Call the result with that token once the checkout
 * is opened.
 */
export function useSpotStatusOnReturn(pagePath: string) {
  const [token, setToken] = useState<string | null>(null);
  useReturnFromCheckout(token === null ? null : spotStatusPath(pagePath, token));
  return setToken;
}

/**
 * An action that ends by leaving the page: it stays pending from the tap until
 * the next document takes over, so a second tap cannot send it again. `key`
 * tells apart two actions that share the lock, so only the tapped one spins.
 *
 * `leave` is for a departure the visitor may return from with this page still
 * alive: the lock opens again when they do.
 */
export function usePendingUntilLeave<K extends string = 'send'>() {
  const [pending, setPending] = useState<K | null>(null);
  const [away, setAway] = useState(false);
  // A ref besides the state: two taps can land in one render.
  const held = useRef(false);

  const stop = useCallback(() => {
    held.current = false;
    setPending(null);
    setAway(false);
  }, []);

  // Restored from the back/forward cache, the page comes back as it was left.
  useEffect(() => {
    const onPageShow = (event: PageTransitionEvent) => {
      if (event.persisted) stop();
    };
    window.addEventListener('pageshow', onPageShow);
    return () => {
      window.removeEventListener('pageshow', onPageShow);
    };
  }, [stop]);
  // A tab switch only counts once the page was sent away: a request still on
  // its way keeps the lock.
  useReturnToPage(away ? stop : null);

  /** False when an action already holds the lock. */
  const start = useCallback((key: K) => {
    if (held.current) return false;
    held.current = true;
    setPending(key);
    return true;
  }, []);
  const isHeld = useCallback(() => held.current, []);
  const leave = useCallback((url: string) => {
    setAway(true);
    navigateTo(url);
  }, []);

  return { pending, start, stop, isHeld, leave };
}
