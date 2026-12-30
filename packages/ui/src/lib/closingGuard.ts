import type { DOMAttributes, SyntheticEvent } from 'react';

type GuardedProps = Pick<DOMAttributes<HTMLElement>, 'onClickCapture' | 'onKeyDownCapture' | 'onSubmitCapture'>;

/** Stops an event that starts inside content already playing its exit animation. */
function refused(event: SyntheticEvent<HTMLElement>): boolean {
  const content = event.currentTarget;
  // `contains`: a dialog portaled from inside this one bubbles through here too, and is not closing.
  if (content.getAttribute('data-state') !== 'closed' || !content.contains(event.target as Node)) return false;
  event.preventDefault();
  event.stopPropagation();
  return true;
}

/**
 * Capture handlers for Radix dialog and sheet content. Closing content stays mounted
 * and focused until its exit ends, with its mutation already settled, so without
 * this a second click or a repeated Enter sends the same request again.
 * `pointer-events` alone does not stop the keyboard. Escape and Tab pass through.
 */
export function refuseWhileClosing({ onClickCapture, onKeyDownCapture, onSubmitCapture }: GuardedProps): GuardedProps {
  return {
    onClickCapture: (event) => {
      if (!refused(event)) onClickCapture?.(event);
    },
    onKeyDownCapture: (event) => {
      if ((event.key === 'Enter' || event.key === ' ') && refused(event)) return;
      onKeyDownCapture?.(event);
    },
    onSubmitCapture: (event) => {
      if (!refused(event)) onSubmitCapture?.(event);
    },
  };
}
