// Long enough for a healthy refetch; past it the dialog closes and the query finishes on its own.
const MAX_WAIT_MS = 4000;

/**
 * Lets a mutation's `onSuccess` hold the dialog open until the screen behind it
 * is up to date. It never rejects and never waits forever: the write already
 * succeeded, so a failed or slow refetch must not undo that for the person.
 */
export function settleRefresh(...refreshes: Promise<unknown>[]): Promise<void> {
  return new Promise((resolve) => {
    const timer = setTimeout(resolve, MAX_WAIT_MS);
    void Promise.allSettled(refreshes).then(() => {
      clearTimeout(timer);
      resolve();
    });
  });
}
