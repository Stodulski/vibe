import { describe, it, expect, vi } from 'vitest';
import { renderWithProviders, screen } from '@/test/test-utils';
import { ClientDetail } from './ClientDetail';
import { ES_AR } from '@/shared/i18n/es_AR';
import { makeClient } from '@/test/factories';

vi.mock('../hooks/useClient', () => ({
  useClient: () => ({ data: undefined, isError: true, isFetching: false, refetch: vi.fn() }),
}));

describe('ClientDetail recent bookings', () => {
  // A failed load used to read as a client who never booked.
  it('says the load failed, not that there are no bookings', () => {
    renderWithProviders(<ClientDetail open client={makeClient()} complexId="c1" onClose={vi.fn()} onBlock={vi.fn()} />);

    expect(screen.getByRole('alert')).toHaveTextContent(ES_AR.common.loadError);
    expect(screen.getByRole('button', { name: ES_AR.layout.retry })).toBeInTheDocument();
    expect(screen.queryByText(ES_AR.common.noResults)).not.toBeInTheDocument();
  });
});
