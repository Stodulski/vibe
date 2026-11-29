import { describe, it, expect } from 'vitest';
import { initialScrollMinute } from './initialScroll';

// The grid draws all 24 hours. Opening it at midnight showed the owner an
// empty block of night; it now opens where the day's bookings are.
describe('initialScrollMinute', () => {
  it('opens a future day at the opening time', () => {
    expect(initialScrollMinute({ isToday: false, nowMin: null, openTime: '08:00' })).toBe(8 * 60);
  });

  it('opens today at the opening time before the club opens', () => {
    expect(initialScrollMinute({ isToday: true, nowMin: 6 * 60 + 10, openTime: '08:00' })).toBe(8 * 60);
  });

  it('opens today an hour before now once the club is open, on the hour', () => {
    expect(initialScrollMinute({ isToday: true, nowMin: 19 * 60 + 40, openTime: '08:00' })).toBe(18 * 60);
  });

  it('falls back to 08:00 when the day has no schedule', () => {
    expect(initialScrollMinute({ isToday: false, nowMin: null, openTime: undefined })).toBe(8 * 60);
  });
});
