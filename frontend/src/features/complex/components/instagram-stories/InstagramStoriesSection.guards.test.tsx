import { describe, it, expect, vi, beforeEach } from 'vitest';
import { http, HttpResponse } from 'msw';
import userEvent from '@testing-library/user-event';
import { Link, useLocation } from 'react-router-dom';
import { renderWithProviders, screen, waitFor, within } from '@/test/test-utils';
import { server } from '@/test/msw/server';
import { makeComplex } from '@/test/factories';
import { ES_AR } from '@/shared/i18n/es_AR';
import { InstagramConnectCard } from '../InstagramConnectCard';

vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }));

const t = ES_AR.instagram.stories;

function connected() {
  server.use(
    http.get('*/complexes/:complexId/instagram', () =>
      HttpResponse.json({
        enabled: true,
        connected: true,
        needs_reconnect: false,
        username: 'club.padel',
        account_type: 'BUSINESS',
        expires_at: null,
      }),
    ),
  );
}

function renderCard() {
  renderWithProviders(<InstagramConnectCard complexId="c1" slug="los-alamos" />);
}

const saveButton = () => screen.findByRole('button', { name: t.save });

/** Answers the complex list the panel reads the Mercado Pago connection from. */
function paymentsEnabled(enabled: boolean) {
  const read = vi.fn();
  server.use(
    http.get('*/complexes', () => {
      read();
      return HttpResponse.json({ complexes: [makeComplex({ payments_enabled: enabled })] });
    }),
  );
  return read;
}

describe('InstagramStoriesSection Mercado Pago notice', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    connected();
  });

  it('warns and links to the connection when the complex has no Mercado Pago, keeping the settings editable', async () => {
    paymentsEnabled(false);
    renderCard();

    const link = await screen.findByRole('link', { name: t.paymentsNoticeAction });
    expect(link).toHaveAttribute('href', '/settings?tab=billing');
    expect(screen.getByRole('switch', { name: t.freed })).toBeEnabled();
  });

  it('says nothing when Mercado Pago is connected', async () => {
    const read = paymentsEnabled(true);
    renderCard();

    await saveButton();
    await waitFor(() => {
      expect(read).toHaveBeenCalled();
    });
    expect(screen.queryByRole('link', { name: t.paymentsNoticeAction })).not.toBeInTheDocument();
  });

  it('says nothing when the connection could not be read', async () => {
    const read = vi.fn();
    server.use(
      http.get('*/complexes', () => {
        read();
        return new HttpResponse(null, { status: 500 });
      }),
    );
    renderCard();

    await saveButton();
    await waitFor(() => {
      expect(read).toHaveBeenCalled();
    });
    expect(screen.queryByRole('link', { name: t.paymentsNoticeAction })).not.toBeInTheDocument();
  });
});

function CurrentPath() {
  return <output aria-label="path">{useLocation().pathname}</output>;
}

describe('InstagramStoriesSection unsaved changes', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    connected();
  });

  function renderWithExit() {
    renderWithProviders(
      <>
        <Link to="/elsewhere">salir</Link>
        <CurrentPath />
        <InstagramConnectCard complexId="c1" slug="los-alamos" />
      </>,
    );
  }

  const path = () => screen.getByRole('status', { name: 'path' });

  it('asks before leaving, and staying keeps what was chosen', async () => {
    const user = userEvent.setup();
    renderWithExit();

    await user.click(await screen.findByRole('switch', { name: t.freed }));
    await user.click(screen.getByRole('link', { name: 'salir' }));

    const dialog = await screen.findByRole('alertdialog');
    expect(dialog).toHaveTextContent(ES_AR.common.unsavedChangesTitle);
    await user.click(within(dialog).getByRole('button', { name: ES_AR.common.cancel }));

    await waitFor(() => {
      expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument();
    });
    expect(path()).toHaveTextContent(/^\/$/);
    expect(screen.getByRole('switch', { name: t.freed })).toBeChecked();
  });

  it('leaves without asking once the changes are saved', async () => {
    const user = userEvent.setup();
    server.use(
      http.put('*/complexes/:complexId/instagram/stories', async ({ request }) =>
        HttpResponse.json({ settings: await request.json() }),
      ),
    );
    renderWithExit();

    await user.click(await screen.findByRole('switch', { name: t.freed }));
    await user.click(await saveButton());
    await waitFor(async () => {
      expect(await saveButton()).toBeDisabled();
    });
    await user.click(screen.getByRole('link', { name: 'salir' }));

    await waitFor(() => {
      expect(path()).toHaveTextContent('/elsewhere');
    });
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument();
  });
});
