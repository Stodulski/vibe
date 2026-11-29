import { describe, it, expect } from 'vitest';
import { buildProfileChecklist, MIN_DESCRIPTION_LENGTH, type ProfileItemId } from './profileChecklist';
import { makeActivePricedCourt, makeCompleteComplex, makeCourt, makePrice } from '@/test/factories';
import type { Complex, CourtWithPrices, Schedule } from '@/shared/types/api.types';

interface Input {
  complex: Complex;
  courts: CourtWithPrices[];
  schedules: Schedule[];
  hasBookings: boolean | undefined;
  linkShared: boolean;
}

function schedule(overrides: Partial<Schedule> = {}): Schedule {
  return {
    id: 's1',
    complex_id: 'c1',
    day: 'monday',
    open_time: '08:00',
    close_time: '23:00',
    is_closed: false,
    ...overrides,
  };
}

function doneById(input: Input): Record<ProfileItemId, boolean> {
  return Object.fromEntries(buildProfileChecklist(input).map((item) => [item.id, item.done])) as Record<
    ProfileItemId,
    boolean
  >;
}

/** Everything done: a complete complex open on Mondays, its court priced that day, bookings and a shared link. */
function completeInput(): Input {
  return {
    complex: makeCompleteComplex(),
    courts: [makeActivePricedCourt()],
    schedules: [schedule({ day: 'monday' }), schedule({ day: 'tuesday', is_closed: true })],
    hasBookings: true,
    linkShared: true,
  };
}

describe('buildProfileChecklist', () => {
  // Owner order (2026-11-28): what gets the club its first bookings comes
  // before what dresses up the public page.
  it('puts prices, first bookings, the shared link and MercadoPago before the profile details', () => {
    const ids = buildProfileChecklist(completeInput()).map((item) => item.id);

    expect(ids).toEqual([
      'pricedCourt',
      'firstBookings',
      'shareLink',
      'mercadoPago',
      'cover',
      'logo',
      'description',
      'amenities',
      'location',
      'phone',
    ]);
  });

  it('marks every item done for a complete profile with a priced court', () => {
    const done = doneById(completeInput());

    expect(Object.values(done).every(Boolean)).toBe(true);
  });

  it.each<[ProfileItemId, Partial<Complex>]>([
    ['cover', { cover_url: null }],
    ['cover', { cover_url: '   ' }],
    ['logo', { logo_url: null }],
    ['description', { description: null }],
    ['description', { description: '   ' }],
    ['description', { description: 'x'.repeat(MIN_DESCRIPTION_LENGTH - 1) }],
    ['amenities', { amenities: [] }],
    ['location', { latitude: null }],
    ['location', { longitude: null }],
    ['phone', { phone: '  ' }],
    ['mercadoPago', { payments_enabled: false }],
  ])('leaves %s open when the complex has %o', (id, override) => {
    const done = doneById({ ...completeInput(), complex: makeCompleteComplex(override) });

    expect(done[id]).toBe(false);
  });

  it('counts a description of exactly the minimum length, ignoring surrounding spaces', () => {
    const padded = `   ${'x'.repeat(MIN_DESCRIPTION_LENGTH)}   `;

    const done = doneById({ ...completeInput(), complex: makeCompleteComplex({ description: padded }) });

    expect(done.description).toBe(true);
  });

  it('counts a location at zero latitude as set', () => {
    const done = doneById({ ...completeInput(), complex: makeCompleteComplex({ latitude: 0, longitude: 0 }) });

    expect(done.location).toBe(true);
  });
});

describe('buildProfileChecklist: courts', () => {
  it('leaves the court item open when there are no courts', () => {
    expect(doneById({ ...completeInput(), courts: [] }).pricedCourt).toBe(false);
  });

  it('leaves the court item open when the only court is inactive', () => {
    const inactive = { ...makeActivePricedCourt(), is_active: false };

    expect(doneById({ ...completeInput(), courts: [inactive] }).pricedCourt).toBe(false);
  });

  it('leaves the court item open when an active court has no price', () => {
    const unpriced = { ...makeCourt({ is_active: true }), prices: [] };

    expect(doneById({ ...completeInput(), courts: [unpriced] }).pricedCourt).toBe(false);
  });

  it('leaves the court item open when the only price is zero', () => {
    const free = { ...makeCourt({ is_active: true }), prices: [makePrice({ price: 0 })] };

    expect(doneById({ ...completeInput(), courts: [free] }).pricedCourt).toBe(false);
  });

  // A day the venue opens with no rate shows no times to book, so a court
  // priced only some days is not done yet. A closed day needs no price.
  it('leaves the court item open while an open day has no price', () => {
    const schedules = [schedule({ day: 'monday' }), schedule({ day: 'wednesday' })];

    expect(doneById({ ...completeInput(), schedules }).pricedCourt).toBe(false);
  });

  it('leaves the court item open when a second active court lacks an open day', () => {
    const second = { ...makeCourt({ id: 'ct2', is_active: true }), prices: [] };

    expect(doneById({ ...completeInput(), courts: [makeActivePricedCourt(), second] }).pricedCourt).toBe(false);
  });
});

describe('buildProfileChecklist: getting started', () => {
  it('leaves first bookings open until the complex has one', () => {
    expect(doneById({ ...completeInput(), hasBookings: false }).firstBookings).toBe(false);
  });

  // A server that predates has_bookings says nothing; not knowing is not a
  // reason to tell an owner with a full calendar to load bookings.
  it('does not ask for first bookings when the server does not say', () => {
    expect(doneById({ ...completeInput(), hasBookings: undefined }).firstBookings).toBe(true);
  });

  it('leaves the shared link open until the owner shares or copies it', () => {
    expect(doneById({ ...completeInput(), linkShared: false }).shareLink).toBe(false);
  });
});
