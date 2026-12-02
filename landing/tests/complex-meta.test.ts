/**
 * Head copy of the complex page: the backend prerender's title and description, the
 * canonical URL, the share image fallback and the JSON-LD escaping. Run with `pnpm test:unit`.
 */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { serpWidth, SERP } from '../src/lib/serp-width.ts';
import {
  complexCanonical,
  complexHead,
  type ComplexHeadInput,
  goneDescription,
  goneHeadline,
  goneLead,
  goneTitle,
  jsonLdScript,
  joinSpanish,
} from '../src/lib/complex-meta.ts';
import { DEFAULT_SHARE_IMAGE } from '../src/lib/storefront.ts';

const base = {
  slug: 'club-sur',
  name: 'Club Sur',
  city: 'Banfield',
  sports: ['Pádel', 'Tenis'],
  services: ['Estacionamiento', 'Duchas'],
};

test('title names the complex, its sports and its city, then the app', () => {
  assert.equal(complexHead(base).title, 'Club Sur: canchas de pádel y tenis en Banfield | Vibe');
});

test('title falls back to the top sport when the full title is over 60 characters', () => {
  assert.equal(
    complexHead({ ...base, name: 'Club Sur Norte', sports: ['Pádel', 'Tenis', 'Fútbol'] }).title,
    'Club Sur Norte: canchas de pádel en Banfield | Vibe',
  );
});

test('title keeps the generic copy when even the top sport does not fit, or there are no sports', () => {
  assert.equal(complexHead({ ...base, sports: [] }).title, 'Club Sur en Banfield - Reservá tu cancha | Vibe');
});

test('title drops the city when the generic copy with it is over 60 characters', () => {
  const title = complexHead({
    ...base,
    name: 'Primer tiempo',
    city: 'San Fernando del Valle de Catamarca',
    sports: ['Fútbol', 'Pádel', 'Tenis', 'Vóley'],
  }).title;
  assert.equal(title, 'Primer tiempo - Reservá tu cancha | Vibe');
});

test('title is only the complex and the app when even the short generic copy is over 60 characters', () => {
  const title = complexHead({
    ...base,
    name: 'Complejo Muy Largo Con Nombre Extenso Para Probar',
    city: 'Ciudad Con Nombre Muy Largo Tambien',
    sports: ['Pádel', 'Tenis'],
  }).title;
  assert.equal(title, 'Complejo Muy Largo Con Nombre Extenso Para Probar | Vibe');
});

// Owner rule: the description carries only facts that hold for months (no
// booking channel, no court count), so a lagging search snippet never reads wrong.
test('description leaves out the booking channel and the court count', () => {
  assert.doesNotMatch(complexHead(base).description, /online|WhatsApp|\d+ canchas?/);
});

test('description stays within 155 characters by dropping the services before the place', () => {
  const head = complexHead({
    ...base,
    services: [
      'Estacionamiento cubierto con acceso para autos grandes',
      'Duchas con agua caliente las veinticuatro horas',
      'Bar y buffet con comida casera',
    ],
  });
  assert.equal(head.description, 'Canchas de pádel y tenis en Club Sur, Banfield.');
  assert.ok(head.description.length <= 155);
});

test('description drops the services when they fit in characters but not in the search snippet', () => {
  const head = complexHead({
    ...base,
    name: 'MUNDO WALL MAMBO WOMBAT',
    services: ['WIFI MAXIMO PARA TODOS', 'VESTUARIOS AMPLIOS MW', 'BAR MW CON MENU DEL DIA'],
  });
  const full = 'Canchas de pádel y tenis en MUNDO WALL MAMBO WOMBAT, Banfield. '
    + 'WIFI MAXIMO PARA TODOS, VESTUARIOS AMPLIOS MW, BAR MW CON MENU DEL DIA.';
  assert.ok(full.length <= 155);
  assert.ok(serpWidth(full, SERP.description.px) > SERP.description.max);
  assert.equal(head.description, 'Canchas de pádel y tenis en MUNDO WALL MAMBO WOMBAT, Banfield.');
  assert.ok(serpWidth(head.description, SERP.description.px) <= SERP.description.max);
});

test('title drops the city when the complex has none', () => {
  assert.equal(complexHead({ ...base, city: '' }).title, 'Club Sur - Reservá tu cancha | Vibe');
});

test('description names the street address between the complex and the city', () => {
  assert.equal(
    complexHead({ ...base, address: 'Av. Siempreviva 742' }).description,
    'Canchas de pádel y tenis en Club Sur, Av. Siempreviva 742, Banfield. Estacionamiento, Duchas.',
  );
});

test('description lists the sports lowercased, then the place and the services', () => {
  assert.equal(
    complexHead(base).description,
    'Canchas de pádel y tenis en Club Sur, Banfield. Estacionamiento, Duchas.',
  );
});

test('description without sports or services falls back to the generic copy', () => {
  assert.equal(
    complexHead({ ...base, sports: [], services: [] }).description,
    'Canchas en Club Sur, Banfield. Horarios y ubicación.',
  );
});

test('description names at most three sports and three services', () => {
  const head = complexHead({
    ...base,
    sports: ['Pádel', 'Tenis', 'Fútbol', 'Básquet'],
    services: ['A', 'B', 'C', 'D'],
  });
  assert.equal(head.description, 'Canchas de pádel, tenis y fútbol en Club Sur, Banfield. A, B, C.');
});

test('canonical is the storefront URL of the complex, with the slug encoded', () => {
  assert.equal(complexCanonical('club sur'), 'https://vibe.com.ar/c/club%20sur');
  assert.equal(complexHead(base).canonical, 'https://vibe.com.ar/c/club-sur');
});

test('share image is the cover or logo when the complex has one, else the generated card of the complex', () => {
  assert.equal(complexHead({ ...base, ownImage: 'https://cdn.example/cover.jpg' }).image, 'https://cdn.example/cover.jpg');
  assert.match(complexHead({ ...base, ownImage: null }).image, /^https:\/\/vibe\.com\.ar\/og\/c\/club-sur\.png\?v=[0-9a-f]{8}$/);
  assert.match(complexHead({ ...base, ownImage: '' }).image, /^https:\/\/vibe\.com\.ar\/og\/c\/club-sur\.png\?v=[0-9a-f]{8}$/);
});

test('a complex with its own picture keeps it and has no generated size or alt', () => {
  const head = complexHead({ ...base, ownImage: 'https://cdn.example/cover.jpg' });
  assert.equal(head.imageWidth, null);
  assert.equal(head.imageHeight, null);
  assert.equal(head.imageAlt, null);
});

test('the generated card declares its 1200x630 size and an alt text without exclamation marks', () => {
  const head = complexHead({ ...base, province: 'Santa Cruz', ownImage: null });
  assert.equal(head.imageWidth, 1200);
  assert.equal(head.imageHeight, 630);
  assert.match(head.imageAlt ?? '', /Club Sur/);
  assert.match(head.imageAlt ?? '', /Banfield/);
  assert.equal((head.imageAlt ?? '').includes('!'), false);
});

test('the generated image URL changes with the facts the card draws and not with the rest of the head copy', () => {
  const image = (input: Partial<ComplexHeadInput> = {}) =>
    complexHead({ ...base, province: 'Santa Cruz', ownImage: null, ...input }).image;
  const version = image({});
  assert.notEqual(image({ name: 'Club Norte' }), version);
  assert.notEqual(image({ city: 'Adrogué' }), version);
  assert.notEqual(image({ province: 'Chubut' }), version);
  assert.notEqual(image({ sports: ['Pádel'] }), version);
  assert.equal(image({ services: ['Bar'] }), version);
});

test('the fallback share image is the 1200x630 site image, not the 300x300 app logo', () => {
  assert.equal(DEFAULT_SHARE_IMAGE, 'https://vibe.com.ar/og-image.png');
});

test('names are trimmed and their inner spaces collapsed before they reach the copy', () => {
  const head = complexHead({ ...base, name: 'La  Zona ', city: ' Rosario ' });
  assert.equal(head.title, 'La Zona: canchas de pádel y tenis en Rosario | Vibe');
  assert.equal(head.description, 'Canchas de pádel y tenis en La Zona, Rosario. Estacionamiento, Duchas.');
  assert.equal(
    complexHead({ ...base, name: 'Afa ', city: 'Rosario', sports: [] }).title,
    'Afa en Rosario - Reservá tu cancha | Vibe',
  );
});

test('locale is es_AR', () => {
  assert.equal(complexHead(base).locale, 'es_AR');
});

test('the gone title names the club and keeps "por Vibe" while it fits in 60 characters', () => {
  assert.equal(goneTitle('Club Viejo'), 'Club Viejo ya no toma reservas por Vibe');
});

test('the gone title drops "por Vibe" when the full title is over 60 characters', () => {
  const title = goneTitle('Club Deportivo Los Amigos de Rosario');
  assert.equal(title, 'Club Deportivo Los Amigos de Rosario ya no toma reservas');
  assert.ok(title.length <= 60);
});

test('the gone H1 always keeps "por Vibe", even when the title drops it', () => {
  assert.equal(goneHeadline('Club Deportivo Los Amigos de Rosario'), 'Club Deportivo Los Amigos de Rosario ya no toma reservas por Vibe');
});

test('the gone description points to the other courts of the city, or to other cities when there are none', () => {
  assert.equal(goneDescription('Rosario', true), 'Mirá otras canchas en Rosario que podés reservar online en Vibe.');
  assert.equal(goneDescription('Rosario', false), 'Mirá las canchas de otras ciudades en Vibe.');
});

test('the gone lead names the city when it has courts to book, and the other cities when it has none', () => {
  assert.equal(goneLead('Rosario', true), 'Pero hay otras canchas en Rosario donde podés reservar online.');
  assert.equal(goneLead('Rosario', false), 'Mirá las canchas de otras ciudades.');
});

test('the gone copy has no exclamation marks and no dashes', () => {
  const copy = [
    goneHeadline('Club Viejo'),
    goneTitle('Club Viejo'),
    goneDescription('Rosario', true),
    goneDescription('Rosario', false),
    goneLead('Rosario', true),
    goneLead('Rosario', false),
  ];
  for (const text of copy) assert.equal(/[!¡—–]/.test(text), false, text);
});

test('joinSpanish uses y before the last item', () => {
  assert.equal(joinSpanish([]), '');
  assert.equal(joinSpanish(['a']), 'a');
  assert.equal(joinSpanish(['a', 'b']), 'a y b');
  assert.equal(joinSpanish(['a', 'b', 'c']), 'a, b y c');
});

test('jsonLdScript escapes markup so a venue name cannot close the script element', () => {
  const body = jsonLdScript({ name: 'Club </script><b>&' });
  assert.ok(!body.includes('</script>'));
  assert.ok(!body.includes('<'));
  assert.equal(JSON.parse(body).name, 'Club </script><b>&');
});

test('jsonLdScript escapes the JavaScript line separators', () => {
  const body = jsonLdScript({ name: 'a b c' });
  assert.ok(!body.includes(' '));
  assert.ok(!body.includes(' '));
  assert.equal(JSON.parse(body).name, 'a b c');
});
