import type { Complex, CourtWithPrices, Schedule } from '@/shared/types/api.types';

// Shared with the settings field, so the hint there and the rule here agree.
export { MIN_DESCRIPTION_LENGTH } from '@/features/complex';
import { MIN_DESCRIPTION_LENGTH } from '@/features/complex';

export type ProfileItemId =
  | 'pricedCourt'
  | 'firstBookings'
  | 'shareLink'
  | 'mercadoPago'
  | 'cover'
  | 'logo'
  | 'description'
  | 'amenities'
  | 'location'
  | 'phone';

export interface ProfileChecklistItem {
  id: ProfileItemId;
  done: boolean;
}

interface ProfileChecklistInput {
  complex: Complex;
  courts: CourtWithPrices[];
  schedules: Schedule[];
  /** `has_bookings` from the dashboard stats; undefined when the server does not send it. */
  hasBookings: boolean | undefined;
  /** Whether the owner has shared or copied the public link from this browser. */
  linkShared: boolean;
}

function isFilled(value: string | null | undefined): boolean {
  return (value ?? '').trim() !== '';
}

/**
 * Every active court has a rate on every day the venue opens. A day with no
 * rate shows no times to book, so a court priced only some days still leaves
 * those days empty on the public page. A closed day needs no price.
 */
function everyOpenDayPriced(courts: CourtWithPrices[], schedules: Schedule[]): boolean {
  const active = courts.filter((court) => court.is_active);
  if (active.length === 0) return false;
  const openDays = schedules.filter((s) => !s.is_closed).map((s) => s.day);
  return active.every(
    (court) =>
      court.prices.some((price) => price.price > 0) &&
      openDays.every((day) => court.prices.some((price) => price.day_type === day && price.price > 0)),
  );
}

/**
 * The checklist for one complex, in the order that gets a new club its first
 * bookings: prices, then loading the week's bookings, then sharing the link,
 * then MercadoPago, and only after those what dresses up the public page
 * (owner, 2026-11-28). Pure: everything it knows comes from its input, so the
 * rules can be tested without rendering anything.
 */
export function buildProfileChecklist({
  complex,
  courts,
  schedules,
  hasBookings,
  linkShared,
}: ProfileChecklistInput): ProfileChecklistItem[] {
  const description = (complex.description ?? '').trim();
  return [
    { id: 'pricedCourt', done: everyOpenDayPriced(courts, schedules) },
    // Unknown counts as done: an older server says nothing, and an owner with
    // a full calendar must not be told to load bookings.
    { id: 'firstBookings', done: hasBookings !== false },
    { id: 'shareLink', done: linkShared },
    // The same flag the settings billing card reads as "conectado" (mp/status `connected`).
    { id: 'mercadoPago', done: complex.payments_enabled },
    { id: 'cover', done: isFilled(complex.cover_url) },
    { id: 'logo', done: isFilled(complex.logo_url) },
    { id: 'description', done: description.length >= MIN_DESCRIPTION_LENGTH },
    { id: 'amenities', done: complex.amenities.length > 0 },
    {
      id: 'location',
      done: typeof complex.latitude === 'number' && typeof complex.longitude === 'number',
    },
    // No "hours" item: the seeded week (08:00-23:00) is a valid answer, and
    // nothing records that the owner reviewed it, so the item could never be
    // ticked by an owner whose real hours are the default ones.
    { id: 'phone', done: isFilled(complex.phone) },
  ];
}
