/**
 * The photo behind a story: the sport the story is about, so a padel court goes behind padel hours
 * and a pitch behind football ones. With several, the most played one wins; with none, the padel
 * photo. Pure, so node:test can run it.
 */
import { normalizeText } from '../copy.ts';

export type KitBackdrop = 'padel' | 'futbol' | 'tenis' | 'basquet' | 'voley' | 'hockey' | 'pickleball';

/** Spanish sport labels (as the stories carry them) and the photo of each, most played first. */
const BACKDROP_OF: Readonly<Record<string, KitBackdrop>> = {
  fútbol: 'futbol',
  pádel: 'padel',
  tenis: 'tenis',
  básquet: 'basquet',
  vóley: 'voley',
  hockey: 'hockey',
  pickleball: 'pickleball',
};

export function kitBackdrop(sports: readonly string[]): KitBackdrop {
  const played = new Set(sports.map((sport) => normalizeText(sport).toLowerCase()));
  const first = Object.keys(BACKDROP_OF).find((label) => played.has(label));
  return first ? BACKDROP_OF[first] : 'padel';
}

/** The photo for a YYYY-MM-DD date: consecutive days take turns, so daily stories do not look the same. */
export function photoOfDay(photos: readonly string[], date: string): string {
  const day = Math.floor(Date.parse(`${date}T00:00:00Z`) / 86_400_000);
  return photos[day % photos.length] ?? photos[0];
}
