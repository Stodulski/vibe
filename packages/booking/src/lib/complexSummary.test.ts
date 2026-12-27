import { describe, expect, it } from 'vitest';
import { complexSummary } from './complexSummary';
import type { Amenity, CourtWithPrices, Schedule } from '../api/types';

function court(sport: CourtWithPrices['sport'], isActive = true): CourtWithPrices {
  return {
    id: `${sport}-${String(Math.random())}`,
    complex_id: 'c1',
    name: 'Cancha',
    sport,
    court_type: 'indoor',
    is_active: isActive,
    has_lighting: true,
    created_at: '',
    updated_at: '',
    prices: [],
  };
}

const EVERY_DAY = ['monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday'];
function week(close = (_: string) => '23:00'): Schedule[] {
  return EVERY_DAY.map(
    (d) => ({ id: d, complex_id: 'c1', day: d, open_time: '08:00', close_time: close(d), is_closed: false }) as Schedule,
  );
}

const complex = { name: 'Grid', city: 'Banfield', amenities: ['parking', 'wifi', 'tournaments'] as Amenity[] };

describe('complexSummary', () => {
  it('states the courts, the city, the shared hours and the services, from the data only', () => {
    expect(complexSummary(complex, [court('padel')], week())).toBe(
      'Grid tiene 1 cancha de pádel en Banfield. Abre todos los días de 08:00 a 23:00. Tiene estacionamiento, Wi-Fi y torneos.',
    );
  });

  it('counts every sport and leaves the hours out when the days differ', () => {
    const summary = complexSummary(
      { ...complex, amenities: [] },
      [court('padel'), court('padel'), court('soccer')],
      week((d) => (d === 'sunday' ? '20:00' : '23:00')),
    );
    expect(summary).toBe('Grid tiene 2 canchas de pádel y 1 cancha de fútbol en Banfield.');
  });

  it('leaves the city out when the complex has none', () => {
    expect(complexSummary({ ...complex, city: '', amenities: [] }, [court('padel')], [])).toBe(
      'Grid tiene 1 cancha de pádel.',
    );
  });

  it('says nothing when the complex has no active court', () => {
    expect(complexSummary(complex, [], week())).toBeNull();
  });
});
