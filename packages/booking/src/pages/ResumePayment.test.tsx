import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { server } from '../test/msw/server';
import { renderBooking, setBookingUrl } from '../test/booking';
import { EVENT, registration } from '../test/eventFixtures';
import { DETAIL, pairRegistration } from '../test/tournamentFixtures';
import { BOOKING_MESSAGES } from '../messages';
import { storeEventRegistrationToken } from '../lib/eventRegistrationStorage';
import { storeTournamentRegistrationToken } from '../lib/tournamentRegistrationStorage';
import { navigateTo } from '../lib/navigation';
import EventPage from './EventPage';
import TournamentPage from './TournamentPage';

vi.mock('../lib/navigation', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/navigation')>()),
  navigateTo: vi.fn(),
}));

const t = BOOKING_MESSAGES.events;
const HELD_UNTIL = '2099-12-01T10:15:00-03:00';
const CHECKOUT = 'https://mp.test/pay?pref=1';

interface Kind {
  name: 'event' | 'tournament';
  path: string;
  store: () => void;
  open: (search?: string) => void;
  spot: (status: 'held' | 'confirmed' | 'expired') => unknown;
}

const KINDS: Kind[] = [
  {
    name: 'event',
    path: '/c/test-club/events/ev1',
    store: () => {
      storeEventRegistrationToken('ev1', 'tok');
    },
    open: (search = '') => {
      setBookingUrl(`/c/test-club/events/ev1${search}`);
      renderBooking(<EventPage slug="test-club" eventId="ev1" />);
    },
    spot: (status) => registration({ status, held_until: HELD_UNTIL }),
  },
  {
    name: 'tournament',
    path: '/c/test-club/tournaments/t1',
    store: () => {
      storeTournamentRegistrationToken('t1', 'tok');
    },
    open: (search = '') => {
      setBookingUrl(`/c/test-club/tournaments/t1${search}`);
      renderBooking(<TournamentPage slug="test-club" tournamentId="t1" />);
    },
    spot: (status) => pairRegistration({ status, held_until: HELD_UNTIL }),
  },
];

function serve(kind: Kind, status: 'held' | 'confirmed' | 'expired') {
  server.use(
    http.get('*/public/complexes/:slug/events/:id', () => HttpResponse.json({ event: EVENT })),
    http.get('*/public/complexes/:slug/tournaments/:id', () => HttpResponse.json(DETAIL)),
    http.get(`*/public/${kind.name}-registrations/status`, () => HttpResponse.json(kind.spot(status) as object)),
  );
}

/** Answers the checkout route and records what it and the cancel route were sent. */
function serveCheckout(kind: Kind, answer: () => Response) {
  const calls = { checkout: [] as unknown[], cancel: 0 };
  server.use(
    http.post(`*/public/${kind.name}-registrations/checkout`, async ({ request }) => {
      calls.checkout.push(await request.json());
      return answer();
    }),
    http.post(`*/public/${kind.name}-registrations/cancel`, () => {
      calls.cancel += 1;
      return answer();
    }),
  );
  return calls;
}

const open200 = () => HttpResponse.json({ checkout: { mp_init_point: CHECKOUT, expires_at: HELD_UNTIL } });
const conflict = (kind: string) => () =>
  HttpResponse.json(
    { type: `https://vibe.com.ar/problems/${kind}`, title: 'Conflict', status: 409, detail: 'x' },
    { status: 409, headers: { 'Content-Type': 'application/problem+json' } },
  );

beforeEach(() => {
  vi.mocked(navigateTo).mockClear();
  sessionStorage.clear();
});
afterEach(() => {
  vi.useRealTimers();
});

describe.each(KINDS)('resuming an unpaid $name spot', (kind) => {
  it('pays the held spot again after a failed payment, once, without giving it up', async () => {
    serve(kind, 'held');
    kind.store();
    const calls = serveCheckout(kind, open200);
    kind.open('?error=payment_failed');

    await userEvent.setup().dblClick(await screen.findByRole('button', { name: t.resumePayment }));

    await waitFor(() => {
      expect(navigateTo).toHaveBeenCalledWith(CHECKOUT);
    });
    expect(calls).toEqual({ checkout: [{ token: 'tok' }], cancel: 0 });
  });

  it('offers the held spot on a new visit to the page', async () => {
    serve(kind, 'held');
    kind.store();
    serveCheckout(kind, open200);
    kind.open();

    const notice = await screen.findByRole('region', { name: t.unpaidSpotTitle });
    expect(notice).toHaveTextContent('10:15');
    await userEvent.setup().click(screen.getByRole('button', { name: t.resumePayment }));
    await waitFor(() => {
      expect(navigateTo).toHaveBeenCalledWith(CHECKOUT);
    });
  });

  it.each(['confirmed', 'expired'] as const)('offers nothing for a %s spot', async (status) => {
    let read = false;
    serve(kind, status);
    server.use(
      http.get(`*/public/${kind.name}-registrations/status`, () => {
        read = true;
        return HttpResponse.json(kind.spot(status) as object);
      }),
    );
    kind.store();
    kind.open();
    await waitFor(() => {
      expect(read).toBe(true);
    });
    await act(() => new Promise((resolve) => setTimeout(resolve, 50)));
    expect(screen.queryByRole('button', { name: t.resumePayment })).not.toBeInTheDocument();
  });
});

describe.each(KINDS)('an unpaid $name spot paid elsewhere', (kind) => {
  it('goes to the spot when it turns out to be paid', async () => {
    serve(kind, 'held');
    kind.store();
    serveCheckout(kind, conflict('booking-paid'));
    kind.open('?error=payment_failed');
    await userEvent.setup().click(await screen.findByRole('button', { name: t.resumePayment }));
    await waitFor(() => {
      expect(navigateTo).toHaveBeenCalledWith(`${kind.path}?token=tok&registered=1`);
    });
  });

  it('never cancels a spot that was paid in another tab when starting over', async () => {
    serve(kind, 'confirmed');
    kind.store();
    const calls = serveCheckout(kind, open200);
    kind.open('?error=payment_failed');
    await userEvent.setup().click(await screen.findByRole('button', { name: t.paymentFailedStartOver }));
    await waitFor(() => {
      expect(navigateTo).toHaveBeenCalledWith(`${kind.path}?token=tok&registered=1`);
    });
    expect(calls.cancel).toBe(0);
  });
});

describe.each(KINDS)('an unpaid $name spot that cannot be paid now', (kind) => {
  it.each([
    { answer: conflict('payment-in-process'), copy: t.resumeInProcess, again: true },
    { answer: conflict('conflict'), copy: t.resumeGone, again: false },
    { answer: () => new HttpResponse(null, { status: 503 }), copy: t.resumeError, again: true },
  ])('says why it cannot be paid now: $copy', async ({ answer, copy, again }) => {
    serve(kind, 'held');
    kind.store();
    serveCheckout(kind, answer);
    kind.open('?error=payment_failed');
    await userEvent.setup().click(await screen.findByRole('button', { name: t.resumePayment }));

    expect(await screen.findByRole('alert')).toHaveTextContent(copy);
    expect(screen.queryAllByRole('button', { name: t.resumePayment })).toHaveLength(again ? 1 : 0);
    expect(navigateTo).not.toHaveBeenCalled();
  });

  it('waits before offering the payment to someone who just came back', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    serve(kind, 'held');
    kind.open('?token=tok&registered=1');
    await screen.findByText(t.processingTitle);
    expect(screen.queryByRole('button', { name: t.resumePayment })).not.toBeInTheDocument();
    await act(() => vi.advanceTimersByTimeAsync(11_000));
    expect(await screen.findByRole('button', { name: t.resumePayment })).toBeInTheDocument();
  });

  it.each(['&status=approved', '&status=pending', '&collection_status=in_process'])(
    'does not offer a second payment when MercadoPago returned %s',
    async (search) => {
      vi.useFakeTimers({ shouldAdvanceTime: true });
      serve(kind, 'held');
      kind.open(`?token=tok&registered=1${search}`);
      await screen.findByRole('heading', { name: new RegExp(`${t.processingTitle}|${t.underReviewTitle}`) });
      await act(() => vi.advanceTimersByTimeAsync(30_000));
      expect(screen.queryByRole('button', { name: t.resumePayment })).not.toBeInTheDocument();
    },
  );
});

describe.each(KINDS)('starting over on an unpaid $name spot', (kind) => {
  it.each(['resume', 'release'] as const)('runs only the first action tapped (%s)', async (first) => {
    serve(kind, 'held');
    kind.store();
    const calls = { checkout: 0, cancel: 0 };
    const hang = (key: keyof typeof calls) => async () => {
      calls[key] += 1;
      await new Promise((resolve) => setTimeout(resolve, 100));
      return new HttpResponse(null, { status: 503 });
    };
    server.use(
      http.post(`*/public/${kind.name}-registrations/checkout`, hang('checkout')),
      http.post(`*/public/${kind.name}-registrations/cancel`, hang('cancel')),
    );
    kind.open('?error=payment_failed');
    const resume = await screen.findByRole('button', { name: t.resumePayment });
    const release = screen.getByRole('button', { name: t.paymentFailedStartOver });
    const user = userEvent.setup();

    await user.click(first === 'resume' ? resume : release);
    await user.click(first === 'resume' ? release : resume);
    await screen.findByRole('alert');

    expect(calls).toEqual(first === 'resume' ? { checkout: 1, cancel: 0 } : { checkout: 0, cancel: 1 });
  });

  it('goes to the spot when the server finds it paid instead of letting it go', async () => {
    serve(kind, 'held');
    kind.store();
    serveCheckout(kind, conflict('booking-paid'));
    kind.open('?error=payment_failed');
    await userEvent.setup().click(await screen.findByRole('button', { name: t.paymentFailedStartOver }));
    await waitFor(() => {
      expect(navigateTo).toHaveBeenCalledWith(`${kind.path}?token=tok&registered=1`);
    });
  });

  it.each([
    { answer: conflict('payment-in-process'), copy: t.resumeInProcess },
    { answer: () => new HttpResponse(null, { status: 503 }), copy: t.releaseError },
  ])('keeps the spot and says why: $copy', async ({ answer, copy }) => {
    serve(kind, 'held');
    kind.store();
    serveCheckout(kind, answer);
    kind.open('?error=payment_failed');
    await userEvent.setup().click(await screen.findByRole('button', { name: t.paymentFailedStartOver }));
    expect(await screen.findByRole('alert')).toHaveTextContent(copy);
    expect(screen.getByRole('button', { name: t.resumePayment })).toBeEnabled();
  });
});
