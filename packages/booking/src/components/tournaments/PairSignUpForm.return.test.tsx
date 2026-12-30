import { describe, it, expect, vi } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { server } from '../../test/msw/server';
import { renderBooking } from '../../test/booking';
import { switchToAppAndBack } from '../../test/switchToAppAndBack';
import { CAT_OPEN, TOURNAMENT } from '../../test/tournamentFixtures';
import { navigateTo } from '../../lib/navigation';
import { PairSignUpForm } from './PairSignUpForm';

vi.mock('../../lib/navigation', () => ({ navigateTo: vi.fn() }));

/** Types into the `index`-th field with this label: 0 is the payer, 1 the partner. */
async function typeInto(user: ReturnType<typeof userEvent.setup>, label: RegExp, index: number, text: string) {
  const field = screen.getAllByLabelText(label)[index];
  if (!field) throw new Error(`no field ${String(label)} #${String(index)}`);
  await user.type(field, text);
}

async function fillAndPay(user: ReturnType<typeof userEvent.setup>) {
  await typeInto(user, /nombre/i, 0, 'Ana');
  await typeInto(user, /apellido/i, 0, 'Diaz');
  await typeInto(user, /tel.fono/i, 0, '1123456789');
  await typeInto(user, /email/i, 0, 'ana@example.com');
  await typeInto(user, /nombre/i, 1, 'Beto');
  await typeInto(user, /apellido/i, 1, 'Socio');
  await typeInto(user, /tel.fono/i, 1, '1198765432');
  await user.click(screen.getByRole('button', { name: /pagar/i }));
}

describe('PairSignUpForm after the checkout app', () => {
  it('goes to the pair status instead of back to the payment', async () => {
    const bodies: unknown[] = [];
    server.use(
      http.post('*/public/complexes/test-club/tournaments/t1/categories/c-open/pairs', async ({ request }) => {
        bodies.push(await request.json());
        return HttpResponse.json(
          {
            registration: { status: 'held', held_until: '2099-12-01T10:15:00-03:00' },
            token: 'tok-1',
            tournament: TOURNAMENT,
            category: CAT_OPEN,
            mp_init_point: 'https://mp.test/checkout',
            mp_preference_id: 'pref-1',
            service_fee: 0,
            total_price: 1000,
          },
          { status: 201 },
        );
      }),
    );
    const user = userEvent.setup();
    renderBooking(<PairSignUpForm slug="test-club" tournament={TOURNAMENT} category={CAT_OPEN} />);
    await fillAndPay(user);
    await waitFor(() => {
      expect(navigateTo).toHaveBeenCalledTimes(1);
    });

    switchToAppAndBack();

    expect(vi.mocked(navigateTo).mock.calls).toEqual([
      ['https://mp.test/checkout'],
      ['/c/test-club/tournaments/t1?token=tok-1&registered=1', { replace: true }],
    ]);
    expect(bodies).toHaveLength(1);
  });
});
