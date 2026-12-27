import { test } from 'node:test';
import assert from 'node:assert/strict';
import { kitBackdrop, photoOfDay } from '../src/lib/kit/backdrop.ts';

test('the most played sport picks the backdrop, whatever the order of the courts', () => {
  assert.equal(kitBackdrop(['Bochas', 'Pickleball', 'Pádel', 'Fútbol']), 'futbol');
  assert.equal(kitBackdrop(['Tenis']), 'tenis');
  assert.equal(kitBackdrop(['Pádel', 'Tenis']), 'padel');
});

test('a complex with no sport that has a photo gets the padel photo', () => {
  assert.equal(kitBackdrop([]), 'padel');
  assert.equal(kitBackdrop(['Bochas']), 'padel');
});

test('every sport Vibe offers has its own photo', () => {
  const photos = ['Pádel', 'Tenis', 'Fútbol', 'Básquet', 'Vóley', 'Hockey', 'Pickleball'].map((label) => kitBackdrop([label]));
  assert.equal(new Set(photos).size, photos.length);
});

test('consecutive days take turns between the photos, and a sport with one photo always gets it', () => {
  assert.notEqual(photoOfDay(['a', 'b'], '2026-12-31'), photoOfDay(['a', 'b'], '2027-01-01'));
  assert.equal(photoOfDay(['a'], '2026-12-31'), 'a');
});
