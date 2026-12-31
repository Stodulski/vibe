/**
 * The GA4 loader of the home, guides and tutorials: the inline script of AnalyticsLoader.astro,
 * run as shipped against a fake page. Run with `pnpm test:unit`.
 */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import vm from 'node:vm';

const source = readFileSync(new URL('../src/components/AnalyticsLoader.astro', import.meta.url), 'utf8');
const script = source.match(/<script is:inline>([\s\S]*?)<\/script>/)![1];

const REGISTER = 'https://app.vibe.com.ar/register';

type Listener = (event: unknown) => void;

function page(pathname = '/') {
  const listeners: Record<string, Listener[]> = {};
  const scripts: { src: string }[] = [];
  const window: { dataLayer?: ArrayLike<unknown>[] } = {};
  const document = {
    addEventListener: (type: string, listener: Listener) => { (listeners[type] ??= []).push(listener); },
    createElement: () => ({ src: '' }),
    head: { appendChild: (node: { src: string }) => scripts.push(node) },
  };
  vm.runInNewContext(script, { window, document, location: { pathname }, Date });
  let prevented = 0;
  const fire = (type: string, target: unknown, extra: object = {}) => {
    const event = { target, button: 0, preventDefault: () => { prevented++; }, ...extra };
    for (const listener of listeners[type] ?? []) listener(event);
  };
  /* JSON round trip: the objects come from another realm, which deepStrictEqual rejects. */
  const queue = () => JSON.parse(JSON.stringify((window.dataLayer ?? []).map(args => Array.from(args))));
  const events = () => queue().filter((q: unknown[]) => q[0] === 'event');
  return { fire, scripts, queue, events, prevented: () => prevented };
}

/* A click target inside a link: closest() answers for the link and for its containers. */
function link({ href = REGISTER, signup = undefined as string | undefined, inside = '' } = {}) {
  const anchor = {
    href,
    dataset: signup ? { signup } : {},
    closest: (selector: string): unknown => {
      if (selector === 'a[href]') return anchor;
      return selector === inside ? {} : null;
    },
  };
  return anchor;
}

const sent = (path: string, place: string) => ['event', 'sign_up_click', { page_path: path, button_place: place }];

test('the queue holds js and config at once, and nothing is downloaded yet', () => {
  const p = page();
  assert.deepEqual(p.queue().map(q => q[0]), ['js', 'config']);
  assert.equal(p.queue()[1][1], 'G-ED09J4C2NY');
  assert.equal(p.scripts.length, 0);
});

test('a click as the first interaction queues one event and loads gtag.js once', () => {
  const p = page('/guias/x');
  const a = link({ signup: 'guide' });
  p.fire('click', a);
  p.fire('keydown', a);
  p.fire('scroll', {});
  assert.deepEqual(p.events(), [sent('/guias/x', 'guide')]);
  assert.equal(p.scripts.length, 1);
  assert.equal(p.scripts[0].src, 'https://www.googletagmanager.com/gtag/js?id=G-ED09J4C2NY');
});

test('the place is the attribute, else the mobile menu or the nav', () => {
  const p = page();
  p.fire('click', link({ signup: 'hero' }));
  p.fire('click', link({ inside: '.mobile-menu' }));
  p.fire('click', link({ inside: '.nav' }));
  p.fire('click', link());
  assert.deepEqual(p.events(), ['hero', 'menu', 'nav', 'other'].map(place => sent('/', place)));
});

test('a middle click counts once, a right click does not', () => {
  const p = page();
  p.fire('auxclick', link({ signup: 'hero' }), { button: 2 });
  assert.deepEqual(p.events(), []);
  p.fire('auxclick', link({ signup: 'hero' }), { button: 1 });
  assert.deepEqual(p.events(), [sent('/', 'hero')]);
});

test('a ctrl click counts once', () => {
  const p = page();
  p.fire('click', link({ signup: 'pricing' }), { ctrlKey: true });
  assert.deepEqual(p.events(), [sent('/', 'pricing')]);
});

test('other links and plain elements record nothing', () => {
  const p = page();
  p.fire('click', link({ href: 'https://app.vibe.com.ar/login' }));
  p.fire('click', { closest: () => null });
  p.fire('auxclick', link({ href: 'https://vibe.com.ar/guias' }), { button: 1 });
  assert.deepEqual(p.events(), []);
});

test('pointing at or focusing a sign-up link loads gtag.js early, without an event', () => {
  for (const type of ['pointerover', 'focusin']) {
    const p = page();
    p.fire(type, link({ href: 'https://app.vibe.com.ar/login' }));
    assert.equal(p.scripts.length, 0);
    p.fire(type, link());
    p.fire(type, link());
    assert.equal(p.scripts.length, 1);
    assert.deepEqual(p.events(), []);
  }
});

test('the navigation is never prevented', () => {
  const p = page();
  p.fire('click', link());
  p.fire('auxclick', link(), { button: 1 });
  assert.equal(p.prevented(), 0);
});
