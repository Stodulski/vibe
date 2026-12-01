/* Every guide and tutorial is listed under exactly one topic, and the table-of-contents
   ids are stable and unique. Run with `pnpm test:unit`. */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { guias } from '../src/data/guias.ts';
import { tutoriales } from '../src/data/tutoriales.ts';
import { agrupar, anclaDe, anclas, TEMAS_GUIAS, TEMAS_TUTORIALES } from '../src/data/temas.ts';

test('every guide appears in exactly one topic', () => {
  const slugs = agrupar(guias, TEMAS_GUIAS).flatMap(g => g.entradas.map(e => e.slug));
  assert.deepEqual([...slugs].sort(), guias.map(g => g.slug).sort());
});

test('every tutorial appears in exactly one topic', () => {
  const slugs = agrupar(tutoriales, TEMAS_TUTORIALES).flatMap(g => g.entradas.map(e => e.slug));
  assert.deepEqual([...slugs].sort(), tutoriales.map(t => t.slug).sort());
});

test('an entry in no topic, or in two, fails the build', () => {
  const a = { slug: 'a' };
  const b = { slug: 'b' };
  assert.throws(() => agrupar([a, b], [{ titulo: 'x', slugs: ['a'] }]), /sin tema: b/);
  assert.throws(
    () => agrupar([a], [{ titulo: 'x', slugs: ['a'] }, { titulo: 'y', slugs: ['a'] }]),
    /mas de un tema/,
  );
});

test('anchor ids drop accents and punctuation, and repeats get a suffix', () => {
  assert.equal(anclaDe('¿Cuánto cobra MercadoPago?'), 'cuanto-cobra-mercadopago');
  assert.deepEqual(anclas(['Costos', 'Costos', 'Preguntas'], ['preguntas']), ['costos', 'costos-2', 'preguntas-2']);
});

test('the headings of every guide give unique ids', () => {
  for (const g of guias) {
    const ids = anclas(g.bloques.map(b => b.heading), ['preguntas']);
    assert.equal(new Set(ids).size, ids.length, g.slug);
  }
});
