import { VENUE_TIME_ZONE } from './venueDate';

/** The venue's clock time an unpaid spot is released at, while that is still ahead. */
export function releaseTime(heldUntil: string | undefined): string | null {
  if (!heldUntil || Date.parse(heldUntil) <= Date.now()) return null;
  return new Intl.DateTimeFormat('es-AR', {
    timeZone: VENUE_TIME_ZONE,
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(new Date(heldUntil));
}

/** The page that reads what became of a spot, by its token. `pagePath` is its event's or tournament's. */
export function spotStatusPath(pagePath: string, token: string): string {
  return `${pagePath}?token=${encodeURIComponent(token)}&registered=1`;
}
