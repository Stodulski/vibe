/**
 * The words the share image draws: the name, the place and the sports line. Run with
 * `pnpm test:unit`.
 */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { complexCardText } from '../src/lib/og/complex-card.ts';

const facts = {
  name: 'La Zona F5',
  city: 'Caleta Olivia',
  province: 'Santa Cruz',
  sports: ['Pádel', 'Fútbol'],
};

test('the place is the city and the province, separated by a comma', () => {
  assert.equal(complexCardText(facts, 'la-zona-f5').place, 'Caleta Olivia, Santa Cruz');
});

test('the place keeps whichever of city and province the complex has', () => {
  assert.equal(complexCardText({ ...facts, province: '' }, 'la-zona-f5').place, 'Caleta Olivia');
  assert.equal(complexCardText({ ...facts, city: '' }, 'la-zona-f5').place, 'Santa Cruz');
  assert.equal(complexCardText({ ...facts, city: '', province: '' }, 'la-zona-f5').place, '');
});

test('the sports line joins the sports with a middle dot, in the order given', () => {
  assert.equal(complexCardText(facts, 'la-zona-f5').sports, 'Pádel - Fútbol');
});

test('the sports line is empty when the complex has no active sport', () => {
  assert.equal(complexCardText({ ...facts, sports: [] }, 'la-zona-f5').sports, '');
});

test('the name keeps its words and drops the stray spaces around them', () => {
  assert.equal(complexCardText({ ...facts, name: '  La   Zona  F5 ' }, 'la-zona-f5').name, 'La Zona F5');
});

test('the copy the card adds never carries an exclamation mark', () => {
  const card = complexCardText(facts, 'la-zona-f5');
  for (const text of [card.place, card.sports]) assert.equal(/[!¡]/.test(text), false, text);
});

test('the card draws no character its font lacks', () => {
  const card = complexCardText({ ...facts, name: 'La Zona ⚽ F5', city: 'Caleta 🌊 Olivia', province: '🇦🇷' }, 'la-zona-f5');
  assert.equal(card.name, 'La Zona F5');
  assert.equal(card.place, 'Caleta Olivia');
});

test('a name that is only emoji is drawn from the slug', () => {
  assert.equal(complexCardText({ ...facts, name: '⚽🎾' }, 'la-zona-f5').name, 'La zona f5');
});
