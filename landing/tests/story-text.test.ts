/**
 * The words of the Instagram stories: which hours a "free today" story lists and when a "slot
 * freed" story may be drawn at all. A story never shows an hour that is not bookable right now.
 * Run with `pnpm test:unit`.
 */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  dayLabel,
  emptyFreeText,
  needsPreviousNight,
  parseStoryRequest,
  storyParts,
  storyText,
  type StoryAvailability,
} from '../src/lib/story/story-text.ts';

const facts = { name: 'La Zona F5', city: 'Caleta Olivia', province: 'Santa Cruz', sports: ['Pádel'] };
const LABELS = { padel: 'Pádel', soccer: 'Fútbol' };
const TODAY = '2026-11-19';

function slot(start: string, startMin: number, available: boolean, duration = 90) {
  return { start_time: start, end_time: '', start_min: startMin, duration_minutes: duration, price: 1, available };
}

function availability(): StoryAvailability {
  return {
    date: TODAY,
    is_open: true,
    courts: [
      {
        court_id: 'c1',
        court_name: 'Cancha 1',
        sport: 'padel',
        slots: [slot('21:00', 1260, true), slot('18:00', 1080, true), slot('19:30', 1170, false)],
      },
      {
        court_id: 'c2',
        court_name: 'Cancha 2',
        sport: 'padel',
        slots: [slot('18:00', 1080, true), slot('19:30', 1170, true)],
      },
      { court_id: 'c3', court_name: 'F5', sport: 'soccer', slots: [slot('20:00', 1200, false)] },
    ],
  };
}

const libres = { piece: 'libres', date: TODAY } as const;

test('a free-hours story lists each sport once, its free hours unique and in day order, and skips taken ones', () => {
  const text = storyText(facts, availability(), 'la-zona-f5', libres, TODAY, LABELS);
  assert.ok(text);
  assert.deepEqual(text.sections, [
    { sport: 'Pádel', rows: [{ label: 'Tarde', hours: ['18:00'] }, { label: 'Noche', hours: ['21:00'] }], more: 0 },
  ]);
  assert.equal(`${text.headline} ${text.accent}`, 'Turnos libres hoy');
  assert.equal(text.dateLine, 'Jueves 19');
  assert.equal(text.link, 'vibe.com.ar/c/la-zona-f5');
});

test('a day with no free hour has no story', () => {
  const full = availability();
  for (const court of full.courts) for (const s of court.slots) s.available = false;
  assert.equal(storyText(facts, full, 'la-zona-f5', libres, TODAY, LABELS), null);
  assert.equal(storyText(facts, { ...availability(), is_open: false }, 'la-zona-f5', libres, TODAY, LABELS), null);
});

/** Every half hour from 08:00 to 23:30, plus 00:30 of the same night. */
function openDay() {
  const slots = Array.from({ length: 32 }, (_, i) => {
    const min = 480 + i * 30;
    return slot(`${String(Math.floor(min / 60)).padStart(2, '0')}:${min % 60 === 0 ? '00' : '30'}`, min, true);
  });
  return [...slots, slot('00:30', 1470, true)];
}

const hoursOf = (from: number, to: number) =>
  Array.from({ length: to - from + 1 }, (_, i) => `${String(from + i).padStart(2, '0')}:00`);

test('one sport shows every free hour while the story has room, and says nothing about more', () => {
  const many = availability();
  many.courts[0].slots = openDay();
  many.courts[1].slots = [];
  const padel = storyText(facts, many, 'la-zona-f5', libres, TODAY, LABELS)?.sections[0];
  assert.deepEqual(padel, {
    sport: 'Pádel',
    rows: [
      { label: 'Mañana', hours: hoursOf(8, 11) },
      { label: 'Tarde', hours: hoursOf(12, 18) },
      { label: 'Noche', hours: hoursOf(19, 23) },
    ],
    more: 0,
  });
});

test('a day that does not fit keeps its night whole and counts the hours left out', () => {
  const many = availability();
  many.courts[0].slots = Array.from({ length: 18 }, (_, i) => slot(`${String(6 + i).padStart(2, '0')}:00`, 360 + i * 60, true));
  many.courts[1].slots = [];
  const padel = storyText(facts, many, 'la-zona-f5', libres, TODAY, LABELS)?.sections[0];
  assert.deepEqual(padel?.rows.map((row) => row.hours.length), [4, 7, 5]);
  assert.equal(padel?.more, 2);
});

test('sports sharing a story each show hours from the whole day in unlabeled rows', () => {
  const both = availability();
  both.courts[0].slots = openDay();
  both.courts[1].slots = [];
  both.courts[2].slots = openDay();
  const sections = storyText(facts, both, 'la-zona-f5', libres, TODAY, LABELS)?.sections ?? [];
  assert.deepEqual(sections.map((s) => s.sport), ['Fútbol', 'Pádel']);
  for (const { rows, more } of sections) {
    assert.equal(rows.length, 1);
    assert.equal(rows[0].hours.length + more, 16);
    assert.equal(rows[0].hours[0], '08:00');
    assert.equal(rows[0].hours.at(-1), '23:00');
  }
});

test('only hours on the dot are listed and counted, unless a sport has no other', () => {
  const grid = availability();
  grid.courts[0].slots = [slot('16:00', 960, true), slot('16:30', 990, true), slot('17:00', 1020, true)];
  grid.courts[1].slots = [];
  grid.courts[2].slots = [slot('08:30', 510, true), slot('09:30', 570, true)];
  const sections = storyText(facts, grid, 'la-zona-f5', libres, TODAY, LABELS)?.sections;
  assert.deepEqual(sections, [
    { sport: 'Fútbol', rows: [{ label: '', hours: ['08:30', '09:30'] }], more: 0 },
    { sport: 'Pádel', rows: [{ label: '', hours: ['16:00', '17:00'] }], more: 0 },
  ]);
});

test('the most played sports take the first story, whatever the order of the courts', () => {
  const grid = availability();
  grid.courts = ['pickleball', 'hockey', 'volleyball', 'basketball', 'tennis', 'padel', 'soccer'].map((sport) => ({
    court_id: sport,
    court_name: sport,
    sport,
    slots: [slot('18:00', 1080, true)],
  }));
  const sports = [1, 2, 3, 4].flatMap(
    (part) => storyText(facts, grid, 'la-zona-f5', { ...libres, part }, TODAY, {})?.sports ?? [],
  );
  assert.deepEqual(sports, ['soccer', 'padel', 'tennis', 'basketball', 'volleyball', 'hockey', 'pickleball']);
});

test('every sport with a free hour is in exactly one part, two per story', () => {
  const grid = availability();
  const free = (sport: string, available = true) => ({
    court_id: sport,
    court_name: sport,
    sport,
    slots: [slot('18:00', 1080, available)],
  });
  grid.courts = [free('A'), free('taken', false), free('B'), free('C'), free('D'), free('E')];
  assert.equal(storyParts(grid, LABELS), 3);
  const part = (n?: number) =>
    storyText(facts, grid, 'la-zona-f5', { ...libres, part: n }, TODAY, LABELS)?.sections.map((s) => s.sport);
  assert.deepEqual([part(), part(1), part(2), part(3), part(4)], [['A', 'B'], ['A', 'B'], ['C', 'D'], ['E'], undefined]);
});

test('the headline says tomorrow, and every other day shows its date', () => {
  const tomorrow = storyText(facts, availability(), 'la-zona-f5', { piece: 'libres', date: '2026-11-20' }, TODAY, LABELS);
  assert.equal(tomorrow?.accent, 'mañana');
  assert.equal(tomorrow?.dateLine, 'Viernes 20');
  const later = storyText(facts, availability(), 'la-zona-f5', { piece: 'libres', date: '2026-11-23' }, TODAY, LABELS);
  assert.equal(later?.accent, '');
  assert.equal(later?.dateLine, 'Lunes 23');
});

test('a freed-slot story names the sport and the hour, not the court, while that slot is still free', () => {
  const text = storyText(
    facts,
    availability(),
    'la-zona-f5',
    { piece: 'liberado', date: TODAY, time: '19:30', courtId: 'c2' },
    TODAY,
    LABELS,
  );
  assert.ok(text);
  assert.equal(`${text.headline} ${text.accent}`, 'Se liberó un turno');
  assert.deepEqual(text.sports, ['Pádel'], 'the photo follows the freed court');
  assert.deepEqual(text.slot, { time: '19:30', day: 'Hoy, jueves 19', sport: 'Pádel' });
});

test('a freed-slot story stands for the courts of its sport: it is drawn while any has the slot free', () => {
  const grid = availability();
  const ask = () =>
    storyText(facts, grid, 'la-zona-f5', { piece: 'liberado', date: TODAY, time: '19:30', courtId: 'c1' }, TODAY, LABELS);
  assert.equal(ask()?.slot?.sport, 'Pádel', 'taken on c1, free on c2');
  grid.courts[1].slots[1].available = false;
  grid.courts[2].slots = [slot('19:30', 1170, true)];
  assert.equal(ask(), null, 'free only on a court of another sport');
});

test('a freed-slot story for a slot off the grid or of an unknown court is not drawn', () => {
  const ask = (time: string, courtId: string) =>
    storyText(facts, availability(), 'la-zona-f5', { piece: 'liberado', date: TODAY, time, courtId }, TODAY, LABELS);
  assert.equal(ask('17:00', 'c2'), null, 'not on the grid');
  assert.equal(ask('19:30', 'nope'), null, 'unknown court');
});

test('the part is read from the query', () => {
  assert.equal(parseStoryRequest('libres', new URLSearchParams('parte=2'), TODAY)?.part, 2);
});

test('the request is read from the path and the query, with today as the default date', () => {
  assert.deepEqual(parseStoryRequest('libres', new URLSearchParams(), TODAY), { piece: 'libres', date: TODAY });
  assert.deepEqual(
    parseStoryRequest('liberado', new URLSearchParams('fecha=2026-11-20&hora=19:30&cancha=c2&duracion=90'), TODAY),
    { piece: 'liberado', date: '2026-11-20', time: '19:30', courtId: 'c2', duration: 90 },
  );
});

test('an unknown piece, a bad date or hour, or a freed slot without its court is refused', () => {
  assert.equal(parseStoryRequest('reservar', new URLSearchParams(), TODAY), null);
  assert.equal(parseStoryRequest('libres', new URLSearchParams('fecha=19/11/2026'), TODAY), null);
  assert.equal(parseStoryRequest('liberado', new URLSearchParams('hora=25:00&cancha=c2'), TODAY), null);
  assert.equal(parseStoryRequest('liberado', new URLSearchParams('hora=19:30'), TODAY), null);
  assert.equal(parseStoryRequest('libres', new URLSearchParams('duracion=abc'), TODAY), null);
  assert.equal(parseStoryRequest('libres', new URLSearchParams('parte=0'), TODAY), null);
});

test('the day label carries the date: today, tomorrow, and other days by weekday', () => {
  assert.equal(dayLabel(TODAY, TODAY), 'Hoy, jueves 19');
  assert.equal(dayLabel('2026-11-20', TODAY), 'Mañana, viernes 20');
  assert.equal(dayLabel('2026-11-23', TODAY), 'lunes 23');
});

/** An overnight venue: operating day 2026-11-19 runs past midnight, filed as start_min >= 1440. */
function night(onPrevious: boolean | null, sameDayLateFree = true) {
  const day = availability();
  day.date = '2026-11-20';
  // The 20th's own after-midnight hour is the night of the 21st: never the 00:30 of the 20th.
  day.courts[0].slots = [slot('18:00', 1080, true), slot('00:30', 1470, sameDayLateFree)];
  const previous = availability();
  previous.courts[0].slots = onPrevious === null ? [slot('18:00', 1080, true)] : [slot('00:30', 1470, onPrevious)];
  return { day, previous };
}

const afterMidnight = { piece: 'liberado', date: '2026-11-20', time: '00:30', courtId: 'c1' } as const;

test('a freed slot after midnight is found on the previous operating day, not on the next night', () => {
  const { day, previous } = night(true);
  assert.equal(needsPreviousNight(day, afterMidnight, TODAY), true);
  assert.equal(storyText(facts, day, 'la-zona-f5', afterMidnight, TODAY, LABELS), null, 'the 20th grid alone holds the wrong night');
  const text = storyText(facts, day, 'la-zona-f5', afterMidnight, TODAY, LABELS, previous);
  assert.equal(text?.slot?.time, '00:30');
  assert.equal(text?.slot?.day, 'Mañana, viernes 20');
});

test('a freed slot after midnight taken again on the previous night is not drawn', () => {
  const { day, previous } = night(false);
  assert.equal(storyText(facts, day, 'la-zona-f5', afterMidnight, TODAY, LABELS, previous), null);
  const missing = night(null);
  assert.equal(storyText(facts, missing.day, 'la-zona-f5', afterMidnight, TODAY, LABELS, missing.previous), null);
});

test('a slot that starts on its own operating day needs no previous night', () => {
  const day = availability();
  day.courts[0].slots = [slot('00:30', 30, true)];
  assert.equal(needsPreviousNight(day, afterMidnight, TODAY), false);
  assert.equal(storyText(facts, day, 'la-zona-f5', afterMidnight, TODAY, LABELS)?.slot?.time, '00:30');
  assert.equal(needsPreviousNight(availability(), libres, TODAY), false);
});

test('yesterday is never read: the public grid refuses past dates', () => {
  const { day } = night(false);
  assert.equal(needsPreviousNight(day, { ...afterMidnight, date: TODAY }, TODAY), false);
});

test('the empty preview says no free hours are left, worded for the day', () => {
  const today = emptyFreeText(facts, 'la-zona-f5', libres, TODAY);
  assert.equal(today.empty, 'Hoy no quedan turnos libres');
  assert.equal(today.headline, 'Hoy, jueves 19', 'no "Turnos libres" headline over an empty day');
  assert.equal(emptyFreeText(facts, 'la-zona-f5', { piece: 'libres', date: '2026-11-20' }, TODAY).empty, 'Mañana no quedan turnos libres');
  const later = emptyFreeText(facts, 'la-zona-f5', { piece: 'libres', date: '2026-11-23' }, TODAY);
  assert.equal(later.empty, 'El lunes 23 no quedan turnos libres');
  assert.deepEqual(later.sections, []);
});
