import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { toast } from 'sonner';
import { server } from '../../test/msw/server';
import { renderBooking } from '../../test/booking';
import { switchToAppAndBack } from '../../test/switchToAppAndBack';
import { EVENT } from '../../test/eventFixtures';
import { navigateTo } from '../../lib/navigation';
import type { BookingConfig } from '../../config';
import { BOOKING_MESSAGES } from '../../messages';
import { EventSignUpForm } from './EventSignUpForm';

const t = BOOKING_MESSAGES.publicBooking;

vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn(), info: vi.fn() } }));
vi.mock('../../lib/navigation', () => ({ navigateTo: vi.fn() }));

const turnstile = vi.hoisted(() => ({ onSuccess: undefined as ((token: string) => void) | undefined }));

vi.mock('@marsidev/react-turnstile', () => ({
  Turnstile: (props: { onSuccess?: (token: string) => void }) => {
    turnstile.onSuccess = props.onSuccess;
    return <div data-testid="turnstile-widget" />;
  },
}));

const CONFIG: BookingConfig = {
  apiBaseUrl: 'http://localhost/api/v1',
  publicSiteUrl: 'http://localhost',
  privacyUrl: 'https://vibe.com.ar/privacidad',
  turnstileSiteKey: 'test-site-key',
};

/** A complete 201, so the form reaches the redirect. */
function serveSignUp() {
  const bodies: unknown[] = [];
  server.use(
    http.post('*/public/complexes/test-club/events/ev1/registrations', async ({ request }) => {
      bodies.push(await request.json());
      return HttpResponse.json(
        {
          registration: { status: 'held', held_until: '2030-01-01T12:00:00Z' },
          token: 'tok',
          event: EVENT,
          mp_init_point: 'https://mp.test/pay',
          service_fee: 0,
          total_price: 1000,
        },
        { status: 201 },
      );
    }),
  );
  return bodies;
}

const payButton = () => screen.getByRole('button', { name: /pagar/i });

async function fillAndPay(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText(/nombre/i), 'Ana');
  await user.type(screen.getByLabelText(/apellido/i), 'Diaz');
  await user.type(screen.getByLabelText(/tel.fono/i), '1123456789');
  await user.type(screen.getByLabelText(/email/i), 'ana@example.com');
  await user.click(payButton());
}

function restorePage() {
  act(() => {
    window.dispatchEvent(Object.assign(new Event('pageshow'), { persisted: true }));
  });
}

beforeEach(() => {
  turnstile.onSuccess = undefined;
  vi.mocked(navigateTo).mockClear();
});

describe('EventSignUpForm after the checkout opened', () => {
  it.each([
    ['the app is closed and the tab shows again', switchToAppAndBack],
    ['the browser goes back', restorePage],
  ])('goes to the spot status, never to the payment again, once %s', async (_, comeBack) => {
    const bodies = serveSignUp();
    const user = userEvent.setup();
    renderBooking(<EventSignUpForm slug="test-club" event={EVENT} />, { config: CONFIG });
    act(() => {
      turnstile.onSuccess?.('solved-token');
    });
    await fillAndPay(user);
    await waitFor(() => {
      expect(navigateTo).toHaveBeenCalledTimes(1);
    });

    comeBack();

    expect(vi.mocked(navigateTo).mock.calls).toEqual([
      ['https://mp.test/pay'],
      ['/c/test-club/events/ev1?token=tok&registered=1', { replace: true }],
    ]);
    expect(bodies).toHaveLength(1);
  });
});

describe('EventSignUpForm: a glance at another app while the checkout loads', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  async function payAndGlanceAway() {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    serveSignUp();
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime.bind(vi) });
    renderBooking(<EventSignUpForm slug="test-club" event={EVENT} />, { config: CONFIG });
    act(() => {
      turnstile.onSuccess?.('solved-token');
    });
    await fillAndPay(user);
    await waitFor(() => {
      expect(navigateTo).toHaveBeenCalledTimes(1);
    });
    switchToAppAndBack(1_000);
  }

  it('lets the checkout keep loading', async () => {
    await payAndGlanceAway();

    act(() => {
      vi.advanceTimersByTime(3_000);
    });

    expect(vi.mocked(navigateTo).mock.calls).toEqual([['https://mp.test/pay']]);
  });

  it('goes to the spot status when the checkout never took over', async () => {
    await payAndGlanceAway();

    act(() => {
      vi.advanceTimersByTime(10_000);
    });

    expect(navigateTo).toHaveBeenLastCalledWith('/c/test-club/events/ev1?token=tok&registered=1', { replace: true });
  });
});

describe('EventSignUpForm: a check that never answers', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('frees the button with the challenge error, and a late token sends nothing', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const bodies = serveSignUp();
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime.bind(vi) });
    renderBooking(<EventSignUpForm slug="test-club" event={EVENT} />, { config: CONFIG });
    await fillAndPay(user);
    expect(payButton()).toBeDisabled();

    // Async: the form parks the sign-up a few microtasks after the tap.
    await act(async () => {
      await vi.advanceTimersByTimeAsync(21_000);
    });

    expect(payButton()).toBeEnabled();
    expect(toast.error).toHaveBeenCalledWith(t.turnstileChallengeError, expect.anything());
    act(() => {
      turnstile.onSuccess?.('late-token');
    });
    await new Promise((resolve) => setTimeout(resolve, 20));
    expect(bodies).toHaveLength(0);
  });
});
