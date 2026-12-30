import { describe, it, expect, vi } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import { useBookingActions } from './useBookingActions';
import { makeBooking } from '@/test/factories';

const noShow = vi.fn();
const attended = vi.fn();

vi.mock('./useBookingMutations', () => ({
  useBookingMutations: () => ({
    cancelBooking: { mutate: vi.fn(), isPending: false },
    confirmPayment: { mutate: vi.fn(), isPending: false },
    updateBooking: { mutate: noShow, isPending: false },
    markManualRefund: { mutate: vi.fn(), isPending: false },
    markAttended: { mutate: attended, isPending: false },
  }),
}));

describe('useBookingActions attendance', () => {
  // Two presses can land before the pending state disables anything.
  it('sends one request however fast the marks are pressed', () => {
    const { result } = renderHook(() =>
      useBookingActions({
        selectedComplexId: 'c1',
        selectedDate: '2026-12-29',
        selectedBooking: null,
        setSelectedBooking: vi.fn(),
        setDetailOpen: vi.fn(),
        setCancelOpen: vi.fn(),
        setPaymentOpen: vi.fn(),
        setManualRefundOpen: vi.fn(),
      }),
    );

    act(() => {
      result.current.handleNoShow(makeBooking());
      result.current.handleNoShow(makeBooking());
      result.current.handleAttended(makeBooking());
    });

    expect(noShow).toHaveBeenCalledTimes(1);
    expect(attended).not.toHaveBeenCalled();
  });
});
