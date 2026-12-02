import type { Sport } from '../../api/types';
import basketball from '../../assets/courts/basketball.webp';
import hockey from '../../assets/courts/hockey.webp';
import padel from '../../assets/courts/padel.webp';
import pickleball from '../../assets/courts/pickleball.webp';
import soccer from '../../assets/courts/soccer.webp';
import tennis from '../../assets/courts/tennis.webp';
import volleyball from '../../assets/courts/volleyball.webp';
import { assetUrl } from '../../lib/assetUrl';

/**
 * Each sport's court in 3D, seen from the same isometric angle. The pictures were
 * rendered on black and keyed by brightness, so glass and netting stay see-through:
 * they are made for the page's dark background.
 */
const COURTS: Record<Sport, string> = { basketball, hockey, padel, pickleball, soccer, tennis, volleyball };

/** A sport drawn as its court: the shape a player knows the game by. */
export function SportGlyph({ sport }: { sport: string }) {
  const court = COURTS[sport as Sport] as string | undefined;
  if (!court) {
    return (
      <svg viewBox="0 0 80 52" className="h-16 w-24" fill="none" stroke="currentColor" strokeWidth="1.5" aria-hidden="true">
        <rect x="2" y="2" width="76" height="48" rx="3" />
        <line x1="40" y1="2" x2="40" y2="50" />
      </svg>
    );
  }
  return <img src={assetUrl(court)} alt="" draggable={false} className="h-[68px] w-full object-contain sm:h-[92px]" />;
}
