import { describe, it, expect } from 'vitest';
import { splitByOpeningHours } from './slotGroups';

const SLOTS = ['00:30', '07:30', '08:00', '22:30', '23:00', '23:30'];

// The owner may book outside opening hours (a late match after closing), so
// those times stay on offer, only after the day's own hours instead of first.
describe('splitByOpeningHours', () => {
  it('puts the times inside opening hours first and the rest apart', () => {
    expect(splitByOpeningHours(SLOTS, { open_time: '08:00', close_time: '23:00', is_closed: false })).toEqual({
      inHours: ['08:00', '22:30'],
      outsideHours: ['00:30', '07:30', '23:00', '23:30'],
    });
  });

  it('treats a closing time of 24:00 as the end of the day', () => {
    expect(splitByOpeningHours(SLOTS, { open_time: '08:00', close_time: '24:00', is_closed: false }).inHours).toEqual([
      '08:00',
      '22:30',
      '23:00',
      '23:30',
    ]);
  });

  it('keeps one plain list when the day has no schedule or is closed', () => {
    expect(splitByOpeningHours(SLOTS, undefined)).toEqual({ inHours: SLOTS, outsideHours: [] });
    expect(splitByOpeningHours(SLOTS, { open_time: '08:00', close_time: '23:00', is_closed: true })).toEqual({
      inHours: SLOTS,
      outsideHours: [],
    });
  });
});
