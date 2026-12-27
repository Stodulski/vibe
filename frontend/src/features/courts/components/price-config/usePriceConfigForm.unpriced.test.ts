import { describe, it, expect, vi, beforeEach } from 'vitest';
import { act } from '@testing-library/react';
import { courtsApi } from '../../api/courts.api';
import { renderForm, schedule, submit } from './priceConfigHarness';
import type { DayType } from '@/shared/types/api.types';

vi.mock('../../api/courts.api', () => ({
  courtsApi: { updatePrices: vi.fn() },
}));

vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }));

const WEEK: DayType[] = ['monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday'];

function openWeek() {
  return WEEK.map((day) => schedule({ day, open_time: '08:00', close_time: '23:00' }));
}

function sentDays(): string[] {
  const call = vi.mocked(courtsApi.updatePrices).mock.calls[0];
  return call ? call[2].prices.map((p) => p.day_type) : [];
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(courtsApi.updatePrices).mockResolvedValue({ prices: [] });
});

describe('usePriceConfigForm — open days left without a price', () => {
  it('holds the save and names the open days that would stay unbookable', async () => {
    const { result } = renderForm({ schedules: openWeek() });

    act(() => {
      result.current.form.setValue('monday.price', 30000);
    });
    await submit(result);

    expect(courtsApi.updatePrices).not.toHaveBeenCalled();
    expect(result.current.unpriced).toEqual({ days: WEEK.slice(1), price: 30000 });
  });

  it('copies the price onto those days and saves the whole week', async () => {
    const { result, onClose } = renderForm({ schedules: openWeek() });

    act(() => {
      result.current.form.setValue('monday.price', 30000);
    });
    await submit(result);
    await act(async () => {
      await result.current.fillUnpricedAndSave();
    });

    expect(sentDays()).toEqual(WEEK);
    expect(vi.mocked(courtsApi.updatePrices).mock.calls[0]?.[2].prices.every((p) => p.price === 3000000)).toBe(true);
    expect(onClose).toHaveBeenCalled();
  });

  it('saves only the priced days when the owner keeps the others empty', async () => {
    const { result } = renderForm({ schedules: openWeek() });

    act(() => {
      result.current.form.setValue('monday.price', 30000);
    });
    await submit(result);
    await act(async () => {
      await result.current.saveWithUnpriced();
    });

    expect(sentDays()).toEqual(['monday']);
  });

  it('does not count a day the venue is closed', async () => {
    const schedules = [schedule({ day: 'monday' }), schedule({ day: 'tuesday', is_closed: true })];
    const { result } = renderForm({ schedules });

    act(() => {
      result.current.form.setValue('monday.price', 30000);
    });
    await submit(result);

    expect(sentDays()).toEqual(['monday']);
    expect(result.current.unpriced).toBeNull();
  });
});
