/**
 * The complex's name as a story draws it. Geist has no glyph for emoji or non-Latin scripts and the
 * renderer has no fallback font, so anything else is published as a crossed box.
 * Run with `pnpm test:unit`.
 */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { drawableName } from '../src/lib/story/story-name.ts';
import { emptyFreeText, storyText, type StoryAvailability } from '../src/lib/story/story-text.ts';

const name = (input: string) => drawableName(input, 'club-del-sol');

test('emoji leave the name, with their selectors, joiners, skin tones, flags and keycaps', () => {
  assert.equal(name("O'Higgins Pádel & Fútbol ⚽🎾 Club"), "O'Higgins Pádel & Fútbol Club");
  assert.equal(name('Club ⛹🏽‍♀️ Norte 🇦🇷🏴󠁧󠁢󠁳󠁣󠁴󠁿'), 'Club Norte');
  assert.equal(name('Fútbol 5️⃣ #️⃣'), 'Fútbol 5');
  assert.equal(name('Club⚽Norte'), 'Club Norte');
  assert.equal(name('Pá​del‍'), 'Pádel');
});

test('what Geist draws is kept as written', () => {
  const kept = 'Ñandú Güemes D’Angelo O\'Brien & Cía. · Sede 2 – — (Centro) | 24/7 ¡Vení!';
  assert.equal(name(kept), kept);
});

test('accents written as separate marks are composed, and spaces collapse', () => {
  assert.equal(name('  Pádel   Güemes\t'), 'Pádel Güemes');
});

test('a letter Geist lacks is drawn as its plain form rather than dropped', () => {
  assert.equal(name('Šimić 𝐂𝐥𝐮𝐛'), 'Simic Club');
  assert.equal(name('Norte ‑ Sur'), 'Norte - Sur');
});

test('a separator or bracket left dangling by a removal goes with it', () => {
  assert.equal(name('Padel Club | ⚽'), 'Padel Club');
  assert.equal(name('🎾 - La Red'), 'La Red');
  assert.equal(name('La Red · 🎾 · Centro'), 'La Red · Centro');
  assert.equal(name('La Red (⚽) Sur'), 'La Red Sur');
  assert.equal(name('Pádel & 🎾'), 'Pádel');
  assert.equal(name('Vamos 🎾!'), 'Vamos!');
});

test('a name with nothing readable left is read from the slug', () => {
  assert.equal(name('⚽🎾🏆'), 'Club del sol');
  assert.equal(name('(Клуб) - 球場'), 'Club del sol');
});

test('both stories draw the cleaned name', () => {
  const facts = { name: '⚽ La Zona', city: '', province: '', sports: ['Pádel'] };
  const request = { piece: 'libres' as const, date: '2026-11-19' };
  const grid: StoryAvailability = {
    date: request.date,
    is_open: true,
    courts: [{ court_id: 'a', court_name: 'A', sport: 'padel', slots: [{ start_time: '20:00', start_min: 1200, available: true }] }],
  };
  assert.equal(storyText(facts, grid, 'la-zona', request, request.date, {})?.name, 'La Zona');
  assert.equal(emptyFreeText(facts, 'la-zona', request, request.date).name, 'La Zona');
});
