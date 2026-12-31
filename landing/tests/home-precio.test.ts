/* Lo que la home dice que cuesta Vibe: el cargo sale de precio.ts y la FAQ
   visible y su schema dicen lo mismo. Run with `pnpm test:unit`. */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { faq } from '../src/data/faq.ts';
import { homeJsonLd } from '../src/data/jsonld.ts';
import { CARGO_SERVICIO, CARGO_PUEDE_CAMBIAR, pesos } from '../src/data/precio.ts';

const esGratis = faq.find(f => f.question === '¿Vibe es gratis de verdad?')!;

test('la FAQ de gratis dice el monto, que puede cambiar y quién paga qué', () => {
  assert.ok(esGratis.answer.includes(`${pesos(CARGO_SERVICIO)} de cargo de servicio`), esGratis.answer);
  assert.ok(esGratis.answer.includes(CARGO_PUEDE_CAMBIAR), esGratis.answer);
  assert.ok(esGratis.answer.includes('El complejo solo paga la comisión de Mercado Pago.'), esGratis.answer);
});

test('el FAQPage de la home dice lo mismo que la FAQ visible', () => {
  const schema = homeJsonLd.map(b => JSON.parse(b)).find(b => b['@type'] === 'FAQPage');
  assert.deepEqual(
    schema.mainEntity.map((q: { name: string; acceptedAnswer: { text: string } }) => [q.name, q.acceptedAnswer.text]),
    faq.map(f => [f.question, f.answer]),
  );
});

test('ni la FAQ ni la sección de precio escriben el monto a mano', () => {
  for (const file of ['../src/data/faq.ts', '../src/components/Pricing.astro']) {
    const source = readFileSync(new URL(file, import.meta.url), 'utf8');
    assert.match(source, /\bCARGO_SERVICIO\b/, file);
    assert.doesNotMatch(source, /\$\s?1\.?000\b|\b1\.000\b/, file);
  }
});
