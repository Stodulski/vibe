import type { Amenity, CourtWithPrices, Schedule } from '../api/types';
import { sameHoursAllWeek } from '../components/complex-header/weekSchedule';
import { BOOKING_MESSAGES } from '../messages';
import { orderedAmenities } from './amenities';
import { sportSummaries } from './courtPrices';

const t = BOOKING_MESSAGES;

function joinSpanish(items: readonly string[]): string {
  if (items.length <= 1) return items.join('');
  return `${items.slice(0, -1).join(', ')} y ${items.at(-1) ?? ''}`;
}

/** "estacionamiento", but "Wi-Fi": only a label that is capitalized as a whole word keeps its case. */
function inSentence(label: string): string {
  return /[A-Z]/.test(label.slice(1)) ? label : label.charAt(0).toLowerCase() + label.slice(1);
}

/**
 * A few sentences about the club, built only from its own data, for a page whose
 * owner wrote no description: its courts and city, its hours when every day is the
 * same, and its services. It gives each club's page text of its own instead of the
 * template alone, and states nothing the page does not already show. Null when the
 * club has no active court, since there is then nothing to say.
 */
export function complexSummary(
  complex: { name: string; city: string; amenities: readonly Amenity[] },
  courts: readonly CourtWithPrices[],
  schedules: readonly Schedule[],
): string | null {
  const sports = sportSummaries(courts);
  if (sports.length === 0) return null;

  const courtsPhrase = joinSpanish(
    sports.map(({ sport, courts: count }) => {
      const name = t.courts.sportTypes[sport].toLowerCase();
      return count === 1 ? `1 cancha de ${name}` : `${String(count)} canchas de ${name}`;
    }),
  );
  const city = complex.city.trim();
  const sentences = [`${complex.name.trim()} tiene ${courtsPhrase}${city ? ` en ${city}` : ''}.`];

  const hours = sameHoursAllWeek(schedules);
  if (hours) sentences.push(`Abre todos los días de ${hours.open} a ${hours.close}.`);

  const services = orderedAmenities(complex.amenities).map((a) => inSentence(a.label));
  if (services.length > 0) sentences.push(`Tiene ${joinSpanish(services)}.`);

  return sentences.join(' ');
}
