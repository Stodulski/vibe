import { useState } from 'react';

/** True from the first time `value` differs from what it was on mount. */
export function useHasChanged(value: unknown): boolean {
  const [initial] = useState(value);
  const [changed, setChanged] = useState(false);
  if (!changed && value !== initial) setChanged(true);
  return changed || value !== initial;
}
