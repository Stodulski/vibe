import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { BOOKING_MESSAGES } from '../../messages';
import { AvailabilitySection } from './AvailabilitySection';

const t = BOOKING_MESSAGES;

vi.mock('../../components/CourtSelector', () => ({
  CourtSelector: () => <div data-testid="court-selector">CourtSelector</div>,
}));
vi.mock('../../components/SkeletonSlotGrid', () => ({
  SkeletonSlotGrid: () => <div data-testid="skeleton-grid">Loading</div>,
}));
vi.mock('./FullDayPanel', () => ({
  FullDayPanel: () => <div data-testid="full-day-panel">FullDay</div>,
}));

const noop = () => {
  /* no-op */
};

function renderSection(overrides: Partial<Parameters<typeof AvailabilitySection>[0]> = {}) {
  return render(section(overrides));
}

function section(overrides: Partial<Parameters<typeof AvailabilitySection>[0]>) {
  return (
    <AvailabilitySection
      isLoading={false}
      isError={false}
      onRetry={noop}
      isStale={false}
      isOpen={true}
      dateStr="2026-03-20"
      courts={[]}
      selectedSlot={null}
      onSelect={noop}
      onContinue={noop}
      pendingStartTime={null}
      onPendingStartTimeChange={noop}
      emptyDay={null}
      fullDay={{ slug: 'club-norte', duration: 90, onSelectDate: noop }}
      {...overrides}
    />
  );
}

describe('AvailabilitySection', () => {
  it('shows the loading grid, not the previous hours, while a new date or duration is fetched', () => {
    renderSection({ isStale: true });
    expect(screen.getByTestId('skeleton-grid')).toBeInTheDocument();
    expect(screen.queryByTestId('court-selector')).not.toBeInTheDocument();
  });

  it('shows the hours once the fetch settles', () => {
    renderSection();
    expect(screen.getByTestId('court-selector')).toBeInTheDocument();
    expect(screen.queryByTestId('skeleton-grid')).not.toBeInTheDocument();
  });

  it('renders the error state with a retry button when isError is true, not "closed"', () => {
    renderSection({ isError: true, isOpen: false });
    expect(screen.getByText(t.publicBooking.availabilityLoadError)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: t.publicBooking.tryAgain })).toBeInTheDocument();
    expect(screen.queryByText(t.publicBooking.closed)).not.toBeInTheDocument();
  });

  it('calls onRetry when the retry button is clicked', async () => {
    const onRetry = vi.fn();
    const user = userEvent.setup();
    renderSection({ isError: true, isOpen: false, onRetry });
    await user.click(screen.getByRole('button', { name: t.publicBooking.tryAgain }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it('renders "closed" only when isOpen is false and there is no error', () => {
    renderSection({ isError: false, isOpen: false });
    expect(screen.getByText(t.publicBooking.closed)).toBeInTheDocument();
  });

  it('renders the loading skeleton before evaluating error or open state', () => {
    renderSection({ isLoading: true, isError: true, isOpen: false });
    expect(screen.getByTestId('skeleton-grid')).toBeInTheDocument();
    expect(screen.queryByText(t.publicBooking.availabilityLoadError)).not.toBeInTheDocument();
  });

  it('renders the full-day state when the day has no free slot for any sport or duration', () => {
    renderSection({ emptyDay: 'full' });
    expect(screen.getByTestId('full-day-panel')).toBeInTheDocument();
    expect(screen.queryByTestId('court-selector')).not.toBeInTheDocument();
  });

  it('renders a filter hint, not the full-day state, when a filter hides the free slots', () => {
    renderSection({ emptyDay: 'filtered' });
    expect(screen.getByText(t.publicBooking.noAvailability)).toBeInTheDocument();
    expect(screen.getByText(t.publicBooking.filterHint)).toBeInTheDocument();
    expect(screen.queryByTestId('full-day-panel')).not.toBeInTheDocument();
  });

  it('keeps the skeleton while the other durations are still being checked', () => {
    renderSection({ emptyDay: 'checking' });
    expect(screen.getByTestId('skeleton-grid')).toBeInTheDocument();
    expect(screen.queryByTestId('full-day-panel')).not.toBeInTheDocument();
  });

  it('does not restart the loading grid when the fetch settles into checking the other durations', () => {
    const view = renderSection({ isLoading: true, isOpen: false });
    const grid = screen.getByTestId('skeleton-grid');
    view.rerender(section({ emptyDay: 'checking' }));
    expect(screen.getByTestId('skeleton-grid')).toBe(grid);
  });
});

describe('AvailabilitySection, for someone who arrives from a waitlist email', () => {
  it('says someone booked it first, and that they will be told again, above the hours still on offer', () => {
    renderSection({ waitlistTakenFirst: true });
    expect(screen.getByRole('status')).toHaveTextContent(t.waitlist.takenFirst);
    expect(screen.getByTestId('court-selector')).toBeInTheDocument();
  });

  it('says it too when the whole day is now full', () => {
    renderSection({ waitlistTakenFirst: true, emptyDay: 'full' });
    expect(screen.getByText(t.waitlist.takenFirst)).toBeInTheDocument();
  });

  it('says nothing to a visitor the notice is not about', () => {
    renderSection();
    expect(screen.queryByText(t.waitlist.takenFirst)).not.toBeInTheDocument();
  });
});
