/**
 * The SERP width the SEO gate measures titles and descriptions with. The expected values are
 * Chromium's canvas measure (14px / 20px Arial), which the smoke test also uses. Run with
 * `pnpm test:unit`.
 */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { serpWidth, SERP } from '../src/lib/serp-width.ts';

const near = (actual: number, expected: number) =>
  assert.ok(Math.abs(actual - expected) <= 3, `${actual}px, expected ${expected}px ±3`);

test('a description measures what the canvas measures at 14px', () => {
  near(serpWidth(
    'Sistema de gestión y reservas gratis para canchas de pádel, fútbol, tenis y más: reservas '
      + 'con seña, turnos fijos, torneos, caja, bar y reportes.',
    SERP.description.px,
  ), 875);
});

test('a description Google cuts is over the limit', () => {
  const cut = 'Playtomic Manager es software para clubes de raqueta con planes pagos; Vibe es gratis para el '
    + 'complejo y sirve para cualquier deporte. Qué comparten y qué cambia.';
  near(serpWidth(cut, SERP.description.px), 1039);
  assert.ok(serpWidth(cut, SERP.description.px) > SERP.description.max);
});

test('a title is measured at 20px', () => {
  assert.equal(serpWidth('Vibe', 20), Math.round(serpWidth('Vibe', 100) / 5));
});

test('a character outside the table counts as a digit', () => {
  assert.equal(serpWidth('漢', 100), serpWidth('0', 100));
});
