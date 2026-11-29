import { describe, it, expect } from 'vitest';
import { createBookingSchema, confirmPaymentSchema } from './booking.schema';
import { COUNTER_PAYMENT_METHODS } from '../lib/paymentMethods';

const validBase = {
  court_id: 'court-1',
  duration_minutes: 90,
  client_phone: '+541155550000',
  client_first_name: 'Juan',
  client_last_name: 'Perez',
};

describe('createBookingSchema — whitespace is not a value', () => {
  it('trims the client name and turns whitespace-only notes into an empty string', () => {
    const result = createBookingSchema.safeParse({
      ...validBase,
      client_first_name: '  Juan  ',
      date: '2099-01-01',
      start_time: '10:00',
      notes: '   ',
    });
    expect(result.success).toBe(true);
    if (result.success) {
      expect(result.data.client_first_name).toBe('Juan');
      expect(result.data.notes).toBe('');
    }
  });
});

// The owner often books a regular by first name only; the surname may be
// blank or missing, but a typed one is still capped.
describe('createBookingSchema — surname is optional', () => {
  it.each([[''], ['   '], [undefined]])('accepts a booking whose surname is %j', (lastName) => {
    const result = createBookingSchema.safeParse({
      ...validBase,
      client_last_name: lastName,
      date: '2099-01-01',
      start_time: '10:00',
    });
    expect(result.success).toBe(true);
  });

  it('still refuses a surname over 100 characters', () => {
    const result = createBookingSchema.safeParse({
      ...validBase,
      client_last_name: 'x'.repeat(101),
      date: '2099-01-01',
      start_time: '10:00',
    });
    expect(result.success).toBe(false);
  });
});

/**
 * Approval tests for `createBookingSchema`'s date/time-in-past `.refine`.
 * These capture CURRENT behavior before the guard-ladder refactor (replacing
 * `date.split('-').map(Number)` / `start_time.split(':').map(Number)` with
 * `parseYmd`/`parseHhMm`) so the refactor can be verified as behavior-preserving.
 */
describe('createBookingSchema — time-in-past refine', () => {
  it('accepts a far-future date/time', () => {
    const result = createBookingSchema.safeParse({
      ...validBase,
      date: '2099-01-01',
      start_time: '10:00',
    });

    expect(result.success).toBe(true);
  });

  it('rejects a date/time far in the past', () => {
    const result = createBookingSchema.safeParse({
      ...validBase,
      date: '2000-01-01',
      start_time: '10:00',
    });

    expect(result.success).toBe(false);
    if (!result.success) {
      const startTimeIssue = result.error.issues.find((i) => i.path.includes('start_time'));
      expect(startTimeIssue).toBeDefined();
    }
  });

  it('does not fail the time-in-past check when date is empty (caught by the required-field rule instead)', () => {
    const result = createBookingSchema.safeParse({
      ...validBase,
      date: '',
      start_time: '10:00',
    });

    expect(result.success).toBe(false);
    if (!result.success) {
      // The "date required" issue must be present; the time-in-past refine
      // short-circuits (`if (!date) return true`) and does not add a duplicate.
      const dateRequiredIssue = result.error.issues.find((i) => i.path.includes('date') && i.path.length === 1);
      expect(dateRequiredIssue).toBeDefined();
    }
  });
});

describe('payment_method / method — counter payments accept every method but mercadopago', () => {
  it.each(COUNTER_PAYMENT_METHODS)('createBookingSchema accepts payment_method %s', (method) => {
    const result = createBookingSchema.safeParse({
      ...validBase,
      date: '2099-01-01',
      start_time: '10:00',
      payment_option: 'full',
      payment_method: method,
    });

    expect(result.success).toBe(true);
  });

  it('createBookingSchema refuses mercadopago as a counter payment_method', () => {
    const result = createBookingSchema.safeParse({
      ...validBase,
      date: '2099-01-01',
      start_time: '10:00',
      payment_option: 'full',
      payment_method: 'mercadopago',
    });

    expect(result.success).toBe(false);
  });

  it.each(COUNTER_PAYMENT_METHODS)('confirmPaymentSchema accepts method %s', (method) => {
    const result = confirmPaymentSchema.safeParse({ method, amount: 100 });
    expect(result.success).toBe(true);
  });

  it('confirmPaymentSchema refuses mercadopago as a method', () => {
    const result = confirmPaymentSchema.safeParse({ method: 'mercadopago', amount: 100 });
    expect(result.success).toBe(false);
  });
});
