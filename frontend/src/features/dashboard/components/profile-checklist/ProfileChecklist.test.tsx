import { describe, it, expect, vi, beforeEach } from 'vitest';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ProfileChecklist } from './ProfileChecklist';
import { renderWithProviders } from '@/test/test-utils';
import { useCourts } from '@/features/courts';
import { useSchedules } from '@/features/complex';
import { makeActivePricedCourt, makeCompleteComplex } from '@/test/factories';
import type { Complex, CourtWithPrices, Schedule } from '@/shared/types/api.types';

// Mocked at the hook files: the feature barrels re-export these, so the
// component under test picks up the mocks through the public import path.
vi.mock('@/features/courts/hooks/useCourts', () => ({ useCourts: vi.fn() }));
vi.mock('@/features/complex/hooks/useSchedules', () => ({ useSchedules: vi.fn() }));

const EXPANDED_KEY = 'vibe.profileChecklist.expanded';
const WHY_PHOTOS = 'Las fotos hacen que más jugadores elijan el complejo.';

const MONDAY_OPEN: Schedule[] = [
  { id: 's1', complex_id: 'c1', day: 'monday', open_time: '08:00', close_time: '23:00', is_closed: false },
];

function mockQueries({
  courts,
  schedules = MONDAY_OPEN,
}: {
  courts?: CourtWithPrices[] | undefined;
  schedules?: Schedule[] | undefined;
}) {
  vi.mocked(useCourts).mockReturnValue({ data: courts } as unknown as ReturnType<typeof useCourts>);
  vi.mocked(useSchedules).mockReturnValue({ data: schedules } as unknown as ReturnType<typeof useSchedules>);
}

interface RenderOptions {
  hasBookings?: boolean | undefined;
  linkShared?: boolean;
  onShare?: () => void;
}

function renderChecklist(
  complex: Complex,
  { hasBookings = true, linkShared = true, onShare = vi.fn() }: RenderOptions = {},
) {
  return renderWithProviders(
    <ProfileChecklist complex={complex} hasBookings={hasBookings} linkShared={linkShared} onShare={onShare} />,
  );
}

/** Priced court, cover, logo and description open; everything else done. */
function fourOpen() {
  mockQueries({ courts: [] });
  return makeCompleteComplex({ cover_url: null, logo_url: null, description: null });
}

beforeEach(() => {
  vi.clearAllMocks();
  window.localStorage.clear();
});

describe('ProfileChecklist: collapsed', () => {
  it('renders nothing while the courts or the opening hours are still loading', () => {
    mockQueries({ courts: undefined });
    expect(renderChecklist(makeCompleteComplex()).container).toBeEmptyDOMElement();

    mockQueries({ courts: [makeActivePricedCourt()], schedules: undefined });
    expect(renderChecklist(makeCompleteComplex()).container).toBeEmptyDOMElement();
  });

  it('shows the progress and only the next pending item, prices first', () => {
    renderChecklist(fourOpen());

    expect(screen.getByRole('heading', { name: 'Próximos pasos' })).toBeInTheDocument();
    expect(screen.getByText('6 de 10 listos')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Cargar los precios' })).toHaveAttribute('href', '/courts');
    expect(screen.queryByRole('link', { name: 'Subir la foto de portada' })).not.toBeInTheDocument();
  });

  it('asks for the first bookings before the profile details', () => {
    mockQueries({ courts: [makeActivePricedCourt()] });

    renderChecklist(makeCompleteComplex({ cover_url: null }), { hasBookings: false });

    expect(screen.getByText('Cargar los turnos de esta semana')).toBeInTheDocument();
    // Straight into the new-booking form: the calendar alone opened scrolled
    // past its own "Nueva reserva" button.
    expect(screen.getByRole('link', { name: 'Cargar un turno' })).toHaveAttribute('href', '/bookings?nueva=1');
  });

  it('offers to share the link as a button that shares it', async () => {
    const user = userEvent.setup();
    const onShare = vi.fn();
    mockQueries({ courts: [makeActivePricedCourt()] });

    renderChecklist(makeCompleteComplex(), { linkShared: false, onShare });
    await user.click(screen.getByRole('button', { name: 'Compartir el link' }));

    expect(onShare).toHaveBeenCalledTimes(1);
  });

  it('shows MercadoPago as the next step once everything before it is done', () => {
    mockQueries({ courts: [makeActivePricedCourt()] });

    renderChecklist(makeCompleteComplex({ payments_enabled: false, cover_url: null }));

    expect(screen.getByText('Conectar Mercado Pago para cobrar señas online')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Conectar la cuenta de Mercado Pago' })).toHaveAttribute(
      'href',
      '/settings?tab=billing',
    );
  });
});

describe('ProfileChecklist: expanded', () => {
  it('lists every pending item once in order, each row a link to its destination', async () => {
    const user = userEvent.setup();
    renderChecklist(fourOpen());

    await user.click(screen.getByRole('button', { name: 'Ver los 4 pendientes' }));

    expect(screen.getByRole('button', { name: 'Ocultar pendientes' })).toHaveAttribute('aria-expanded', 'true');
    const rows = within(screen.getByRole('list')).getAllByRole('listitem');
    expect(rows.map((row) => row.textContent)).toEqual([
      'Precios de todos los días',
      'Foto de portada',
      'Logo',
      'Descripción',
    ]);
    expect(screen.getByRole('link', { name: 'Subir la foto de portada' })).toHaveAttribute('href', '/settings');
    expect(screen.queryByText(WHY_PHOTOS)).not.toBeInTheDocument();
  });

  it('collapsing again hides the list and brings back the next item', async () => {
    const user = userEvent.setup();
    renderChecklist(fourOpen());
    await user.click(screen.getByRole('button', { name: 'Ver los 4 pendientes' }));

    await user.click(screen.getByRole('button', { name: 'Ocultar pendientes' }));

    expect(screen.queryByRole('list')).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Cargar los precios' })).toBeInTheDocument();
  });

  it('shows no disclosure when only one item is pending', () => {
    mockQueries({ courts: [makeActivePricedCourt()] });

    renderChecklist(makeCompleteComplex({ description: null }));

    expect(screen.getByRole('link', { name: 'Escribir la descripción' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /pendientes/ })).not.toBeInTheDocument();
  });
});

describe('ProfileChecklist: state', () => {
  it('remembers an expanded choice per browser', async () => {
    const user = userEvent.setup();
    window.localStorage.setItem(EXPANDED_KEY, '1');
    renderChecklist(fourOpen());

    await user.click(screen.getByRole('button', { name: 'Ocultar pendientes' }));

    expect(window.localStorage.getItem(EXPANDED_KEY)).toBe('0');
  });

  it('exposes progress as a progressbar with the completed count', () => {
    renderChecklist(fourOpen());

    const bar = screen.getByRole('progressbar');
    expect(bar).toHaveAttribute('aria-valuenow', '6');
    expect(bar).toHaveAttribute('aria-valuemax', '10');
  });

  it('renders nothing once every item is done', () => {
    mockQueries({ courts: [makeActivePricedCourt()] });

    expect(renderChecklist(makeCompleteComplex()).container).toBeEmptyDOMElement();
  });
});
