import { describe, it, expect, vi } from 'vitest';
import { renderHook } from '@testing-library/react';
import { MemoryRouter, useLocation } from 'react-router-dom';
import type { ReactNode } from 'react';
import { useOpenCreateFromUrl } from './useOpenCreateFromUrl';

function renderAt(url: string, openCreate: () => void) {
  const wrapper = ({ children }: { children: ReactNode }) => (
    <MemoryRouter initialEntries={[url]}>{children}</MemoryRouter>
  );
  return renderHook(
    () => {
      useOpenCreateFromUrl(openCreate);
      return useLocation();
    },
    { wrapper },
  );
}

// The dashboard's "Cargar un turno" lands here with ?nueva=1: the new-booking
// form opens at once instead of leaving a first-time owner on an empty grid.
describe('useOpenCreateFromUrl', () => {
  it('opens the new-booking form once and drops the parameter, keeping the rest', () => {
    const openCreate = vi.fn();

    const { result, rerender } = renderAt('/bookings?date=2026-12-02&nueva=1', openCreate);
    rerender();

    expect(openCreate).toHaveBeenCalledTimes(1);
    expect(result.current.search).toBe('?date=2026-12-02');
  });

  it('does nothing without the parameter', () => {
    const openCreate = vi.fn();

    renderAt('/bookings?date=2026-12-02', openCreate);

    expect(openCreate).not.toHaveBeenCalled();
  });
});
