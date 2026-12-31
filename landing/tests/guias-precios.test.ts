/* Competitor prices in the guides: in pesos, sourced, dated and consistent between
   pages. Run with `pnpm test:unit`. */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { guias, getGuia } from '../src/data/guias.ts';
import { fechaEnTexto } from '../src/data/mercadopago-costos.ts';
import { tutoriales } from '../src/data/tutoriales.ts';

const texto = (v: unknown) => JSON.stringify(v);
const guia = (slug: string) => getGuia(slug)!;
const ATC = 'vibe-o-atc-sports-en-que-se-diferencian';
const CF = 'vibe-o-canchafija-en-que-se-diferencian';
const TURNITO = 'vibe-o-turnito-para-un-complejo-de-canchas';
const COSTOS = 'cuanto-cuesta-un-sistema-de-reservas-para-canchas';
const PADEL = 'software-para-canchas-de-padel';
const F5 = 'software-para-canchas-de-futbol-5';

test('only the guides that show competitor prices carry a price verification date', () => {
  const conFecha = guias.filter(g => g.preciosVerificados).map(g => g.slug).sort();
  assert.deepEqual(conFecha, [TURNITO, CF, ATC, COSTOS].sort());
  for (const slug of conFecha) assert.equal(guia(slug).preciosVerificados, '2026-12-31', slug);
});

test('no guide or tutorial keeps a dollar price or a stale competitor figure', () => {
  const todo = texto([guias, tutoriales]);
  assert.doesNotMatch(todo, /USD|US\$|d[óo]lar/i);
  assert.doesNotMatch(todo, /12\.000 por|24\.500|42\.000|33 ?(%|por ciento)|30 días de prueba/);
  assert.doesNotMatch(todo, /alta en CanchaFija no es automática|dos modelos de precio que hay|hay dos modelos/i);
});

test('the ATC guide shows every plan in pesos', () => {
  const g = texto(guia(ATC));
  for (const precio of ['75.000', '118.000', '154.000', '60.000', '94.000', '123.000',
    '121.000', '186.000', '244.000', '96.500', '148.000', '195.000']) {
    assert.ok(g.includes(`$${precio}`), precio);
  }
});

test('the costs guide has one price table and every row has a source and a date', () => {
  const tablas = guia(COSTOS).bloques.filter(b => b.tipo === 'tabla' && b.fuentes);
  assert.equal(tablas.length, 1);
  const tabla = tablas[0];
  assert.ok(tabla.tipo === 'tabla' && tabla.fuentes);
  const productos = ['ATC', 'CanchaFija', 'Turnito', 'ReservoCancha', 'Complejo', 'Chronos', 'HayPartido'];
  for (const p of productos) assert.ok(tabla.filas.some(f => f[0].startsWith(p)), p);
  for (const fila of tabla.filas) {
    const fuente = tabla.fuentes.find(f => fila[0].startsWith(f.producto));
    assert.ok(fuente, `${fila[0]} has no source`);
    assert.match(fuente.url, /^https:\/\//);
    assert.match(fuente.leido, /^\d{4}-\d{2}-\d{2}$/);
    assert.equal(fila.length, tabla.columnas.length);
  }
});

test('every CanchaFija monthly charge sentence also names the renewal discount', () => {
  const g = guia(CF);
  const textos = [g.metaDescription, g.excerpt, g.respuesta, ...g.faq.map(f => f.answer),
    ...g.bloques.flatMap(b => b.tipo === 'parrafos' ? b.parrafos : [])];
  const cobros = textos.filter(t => /CanchaFija[^.]*cobra[^.]*(abono|plan)|Uno cobra/.test(t));
  assert.ok(cobros.length >= 4, `${cobros.length}`);
  for (const t of cobros) assert.match(t, /renovación[^.]*hasta el 100%/, t);
});

test('Turnito shows its current final prices', () => {
  const g = texto(guia(TURNITO));
  assert.ok(g.includes('$12.700') && g.includes('$25.900'));
});

test('comparison guides and related tutorials link the padel and futbol 5 guides', () => {
  for (const g of guias.filter(x => x.comparacion)) {
    for (const slug of [PADEL, F5]) assert.ok(texto(g.bloques).includes(`/guias/${slug}`), `${g.slug} ${slug}`);
  }
  const enlazadas = tutoriales.map(t => t.guia?.slug);
  assert.ok(enlazadas.includes(PADEL) && enlazadas.includes(F5));
});

test('the futbol 5 H1 names turnos', () => {
  assert.match(guia(F5).title, /turnos/i);
});

test('no excerpt quotes an amount: the home shows them outside its price example', () => {
  for (const g of guias) assert.doesNotMatch(g.excerpt, /\$\s?\d/, g.slug);
});

const tablaDePrecios = () => {
  const t = guia(COSTOS).bloques.find(b => b.tipo === 'tabla' && b.fuentes);
  assert.ok(t && t.tipo === 'tabla');
  return t;
};

test('the price table note carries the same date as the guide header', () => {
  const fecha = fechaEnTexto(guia(COSTOS).preciosVerificados!);
  assert.ok(tablaDePrecios().nota!.startsWith(`Precios verificados el ${fecha}.`));
});

test('every published yearly price shows next to the monthly one, per month', () => {
  const precios = Object.fromEntries(tablaDePrecios().filas.map(f => [`${f[0]} ${f[2]}`, f[1]]));
  assert.equal(precios['Complejo Cancha 1 a 3 canchas'], '$59.000 (anual $47.200)');
  assert.equal(precios['Complejo Club 4 a 6 canchas'], '$99.000 (anual $79.167)');
  assert.equal(precios['Complejo Arena 7 o más canchas'], '$119.000 (anual $95.200)');
  const canchaFija = tablaDePrecios().filas.filter(f => f[0].startsWith('CanchaFija')).map(f => f[1]);
  assert.deepEqual(canchaFija, ['$10.000 (anual $10.000)', '$18.000 (anual $14.400)',
    '$25.000 (anual $20.000)', '$50.000 (anual $40.000)', '$60.000 (anual $48.000)']);
});

test('the capacity column only holds capacity', () => {
  for (const f of tablaDePrecios().filas) assert.doesNotMatch(f[2], /caja|stock/, f[0]);
});

test('no guide claims a subscription costs the booker nothing, or that the booker picks the deposit', () => {
  const todo = texto([guias, tutoriales]);
  assert.doesNotMatch(todo, /no pagan nada extra|paga la cancha y nada más|el abono le sale más barato/i);
  assert.doesNotMatch(todo, /elige al reservar si paga|puede pagar la seña o el total|paga la seña o el total/i);
});
