/**
 * The story picture endpoint's answer: malformed requests and stories with nothing true to show
 * are uncached 404s, so the publisher never posts them; a drawn story is an uncached JPEG; API failures keep the share image's mapping. Reads and render are stubs.
 * Run with `pnpm test:unit`.
 */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ApiError } from '../src/lib/api.ts';
import { storyImageResponse, type StoryImageDeps } from '../src/lib/story/story-response.ts';
import type { StoryAvailability, StoryText } from '../src/lib/story/story-text.ts';

const TODAY = '2026-11-19';
const facts = { name: 'La Zona F5', city: 'Caleta Olivia', province: 'Santa Cruz', sports: ['Pádel'] };

function grid(available: boolean): StoryAvailability {
  return {
    date: TODAY,
    is_open: true,
    courts: [
      {
        court_id: 'c1',
        court_name: 'Cancha 1',
        sport: 'padel',
        slots: [{ start_time: '19:30', start_min: 1170, available }],
      },
    ],
  };
}

function deps(overrides: Partial<StoryImageDeps> = {}): StoryImageDeps & { renders: number } {
  const state = {
    renders: 0,
    readFacts: async () => facts,
    readAvailability: async () => grid(true),
    render: async () => {
      state.renders += 1;
      return new Uint8Array([0xff, 0xd8, 0xff]).buffer;
    },
    today: TODAY,
    labels: { padel: 'Pádel' },
    ...overrides,
  };
  return state;
}

test('a malformed request answers 404 without reading anything', async () => {
  let reads = 0;
  const response = await storyImageResponse('la-zona-f5', 'liberado', new URLSearchParams('hora=19:30'), {
    ...deps(),
    readFacts: async () => {
      reads += 1;
      return facts;
    },
  });
  assert.equal(response.status, 404);
  assert.equal(response.headers.get('Cache-Control'), 'no-store');
  assert.equal(reads, 0);
});

test('a drawn story is a JPEG nobody caches: the grid it shows changes by the minute', async () => {
  const response = await storyImageResponse('la-zona-f5', 'libres', new URLSearchParams(), deps());
  assert.equal(response.status, 200);
  assert.equal(response.headers.get('Content-Type'), 'image/jpeg');
  assert.equal(response.headers.get('Cache-Control'), 'no-store');
});

test('the preview of a day with nothing free draws the empty story; the publisher still gets a 404', async () => {
  const empty = () => deps({ readAvailability: async () => grid(false) });
  let drawn: StoryText | null = null;
  const preview = empty();
  preview.render = async (text) => {
    drawn = text;
    return new Uint8Array([0xff, 0xd8, 0xff]).buffer;
  };
  const shown = await storyImageResponse('la-zona-f5', 'libres', new URLSearchParams('vista=1'), preview);
  assert.equal(shown.status, 200);
  assert.equal(shown.headers.get('Cache-Control'), 'no-store');
  assert.equal((drawn as StoryText | null)?.empty, 'Hoy no quedan turnos libres');

  const publisher = empty();
  const skipped = await storyImageResponse('la-zona-f5', 'libres', new URLSearchParams(), publisher);
  assert.equal(skipped.status, 404);
  assert.equal(publisher.renders, 0);

  const freed = empty();
  const taken = await storyImageResponse('la-zona-f5', 'liberado', new URLSearchParams('hora=19:30&cancha=c1&vista=1'), freed);
  assert.equal(taken.status, 404, 'liberado ignores vista');
  assert.equal(freed.renders, 0);
});

test('a freed slot after midnight reads the previous operating day only when its own day lacks it', async () => {
  const reads: string[] = [];
  const overnight = deps({
    readAvailability: async (_slug, date) => {
      reads.push(date);
      const g = grid(date === '2026-11-19');
      g.date = date;
      g.courts[0].slots = [{ start_time: '00:30', start_min: 1470, available: date === '2026-11-19' }];
      return g;
    },
  });
  const found = await storyImageResponse('la-zona-f5', 'liberado', new URLSearchParams('fecha=2026-11-20&hora=00:30&cancha=c1'), overnight);
  assert.equal(found.status, 200);
  assert.deepEqual(reads, ['2026-11-20', '2026-11-19']);

  reads.length = 0;
  const sameDay = await storyImageResponse('la-zona-f5', 'liberado', new URLSearchParams('hora=19:30&cancha=c1'), deps({
    readAvailability: async (_slug, date) => {
      reads.push(date);
      return grid(true);
    },
  }));
  assert.equal(sameDay.status, 200);
  assert.deepEqual(reads, [TODAY]);

  reads.length = 0;
  const takenToday = await storyImageResponse('la-zona-f5', 'liberado', new URLSearchParams('hora=19:30&cancha=c1'), deps({
    readAvailability: async (_slug, date) => {
      reads.push(date);
      if (date < TODAY) throw new ApiError('unavailable', 422);
      return grid(false);
    },
  }));
  assert.equal(takenToday.status, 404, 'a slot taken today is skipped, not retried on a refused read of yesterday');
  assert.deepEqual(reads, [TODAY]);
});

test('a freed slot taken again answers an uncached 404 and draws nothing', async () => {
  const d = deps({ readAvailability: async () => grid(false) });
  const response = await storyImageResponse('la-zona-f5', 'liberado', new URLSearchParams('hora=19:30&cancha=c1'), d);
  assert.equal(response.status, 404);
  assert.equal(response.headers.get('Cache-Control'), 'no-store');
  assert.equal(d.renders, 0);
});

test('API failures map to 404, 410 and a retryable 503', async () => {
  const fail = (kind: 'not_found' | 'gone' | 'unavailable') =>
    storyImageResponse(
      'la-zona-f5',
      'libres',
      new URLSearchParams(),
      deps({
        readAvailability: async () => {
          throw new ApiError(kind, kind === 'gone' ? 410 : 503);
        },
      }),
    );
  assert.equal((await fail('not_found')).status, 404);
  assert.equal((await fail('gone')).status, 410);
  const down = await fail('unavailable');
  assert.equal(down.status, 503);
  assert.equal(down.headers.get('Retry-After'), '60');
});

test('a free-hours story says how many stories the day needs', async () => {
  const day = grid(true);
  const courts = ['padel', 'soccer', 'tennis'].map((sport) => ({ ...day.courts[0], court_id: sport, sport }));
  const response = await storyImageResponse('la-zona-f5', 'libres', new URLSearchParams(), {
    ...deps(),
    readAvailability: async () => ({ ...day, courts }),
  });
  assert.equal(response.headers.get('X-Story-Parts'), '2');
});

test('a free-hours story reads the shortest booking, so the last hour before closing is listed past midnight too', async () => {
  // A venue open from 20:00 to 02:00: the start times that fit before closing depend on the length asked for.
  const drawn: string[][] = [];
  const overnight = deps({
    readAvailability: async (_slug, _date, duration = 90) => {
      const slots = [];
      for (let min = 20 * 60; min + duration <= 26 * 60; min += 30) {
        const hour = String(Math.floor(min / 60) % 24).padStart(2, '0');
        slots.push({ start_time: `${hour}:${String(min % 60).padStart(2, '0')}`, start_min: min, available: true });
      }
      const day = grid(true);
      return { ...day, courts: [{ ...day.courts[0], slots }] };
    },
    render: async (text) => {
      drawn.push(text.sections.flatMap((section) => section.rows.flatMap((row) => row.hours)));
      return new ArrayBuffer(1);
    },
  });
  await storyImageResponse('club-padel', 'libres', new URLSearchParams(), overnight);
  await storyImageResponse('club-padel', 'libres', new URLSearchParams('duracion=120'), overnight);
  assert.deepEqual(drawn, [
    ['20:00', '21:00', '22:00', '23:00', '00:00', '01:00'],
    ['20:00', '21:00', '22:00', '23:00', '00:00'],
  ]);
});
