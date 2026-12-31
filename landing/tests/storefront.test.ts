/**
 * The robots directive follows the one STOREFRONT_INDEXABLE switch, and error answers
 * stay out of the index whatever the switch says. Run with `pnpm test:unit`.
 */
import { createHash } from 'node:crypto';
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import {
  ASTRO_INLINE_SCRIPT_HASHES,
  isBookPath,
  isUnlistedComplexPath,
  robotsDirective,
  STOREFRONT_INDEXABLE,
  storefrontBookingConfig,
  storefrontRobots,
  STOREFRONT_CSP_REPORT_ONLY,
  STOREFRONT_REPORTING_ENDPOINTS,
  UNLISTED_COMPLEX_SLUGS,
} from '../src/lib/storefront.ts';
import { pageCanonical } from '../src/lib/hub.ts';

test('a successful answer follows the indexable switch', () => {
  assert.equal(robotsDirective(200), STOREFRONT_INDEXABLE ? 'index, follow' : 'noindex');
});

test('error answers are never indexable', () => {
  assert.equal(robotsDirective(404), 'noindex');
  assert.equal(robotsDirective(503), 'noindex');
});

test('booking steps are never indexable, whatever the switch says', () => {
  for (const path of ['/c/club-sur/book', '/c/club-sur/book/confirm', '/c/club-sur/book/success', '/c/club-sur/book/cancel']) {
    assert.equal(storefrontRobots(path, 200), 'noindex', path);
  }
});

test('the sign-up page of an event is a booking step: never indexable, whatever the switch says', () => {
  for (const path of ['/c/club-sur/events/6f1c2a0e', '/c/club-sur/events/6f1c2a0e/']) {
    assert.equal(storefrontRobots(path, 200), 'noindex', path);
    assert.equal(isBookPath(path), true, path);
  }
});

test('the page of a tournament is a booking step: never indexable, whatever the switch says', () => {
  for (const path of ['/c/club-sur/tournaments/6f1c2a0e', '/c/club-sur/tournaments/6f1c2a0e/']) {
    assert.equal(storefrontRobots(path, 200), 'noindex', path);
    assert.equal(isBookPath(path), true, path);
  }
});

test('the pair sign-up of a tournament is a booking step: never indexable, whatever the switch says', () => {
  const path = '/c/club-sur/tournaments/6f1c2a0e/inscripcion';
  assert.equal(storefrontRobots(path, 200), 'noindex', path);
  assert.equal(isBookPath(path), true, path);
});

test('a slug that is called tournaments is the complex page, not a tournament', () => {
  assert.equal(isBookPath('/c/tournaments'), false);
  assert.equal(storefrontRobots('/c/tournamentsclub', 200), robotsDirective(200));
});

test('a slug that is called events is the complex page, not an event', () => {
  assert.equal(isBookPath('/c/events'), false);
  assert.equal(storefrontRobots('/c/eventsclub', 200), robotsDirective(200));
});

test('the complex page follows the switch and the status', () => {
  assert.equal(storefrontRobots('/c/club-sur', 200), robotsDirective(200));
  assert.equal(storefrontRobots('/c/club-sur', 404), 'noindex');
});

test('a deleted complex (410) follows the switch like a live page, and is never noindex of its own', () => {
  assert.equal(robotsDirective(410), robotsDirective(200));
  assert.equal(storefrontRobots('/c/club-viejo', 410), robotsDirective(200));
  if (STOREFRONT_INDEXABLE) assert.notEqual(storefrontRobots('/c/club-viejo', 410), 'noindex');
});

test('a slug that only starts with book is not a booking step', () => {
  assert.equal(storefrontRobots('/c/bookshop', 200), robotsDirective(200));
});

test('the booking config points at the storefront origin and its privacy page', () => {
  assert.deepEqual(storefrontBookingConfig('https://api.vibe.com.ar/api/v1'), {
    apiBaseUrl: 'https://api.vibe.com.ar/api/v1',
    publicSiteUrl: 'https://vibe.com.ar',
    privacyUrl: 'https://vibe.com.ar/privacidad',
  });
});

test('the booking config carries the Turnstile site key when one is set', () => {
  assert.deepEqual(storefrontBookingConfig('https://api.vibe.com.ar/api/v1', '1x00000000000000000000AA'), {
    apiBaseUrl: 'https://api.vibe.com.ar/api/v1',
    publicSiteUrl: 'https://vibe.com.ar',
    privacyUrl: 'https://vibe.com.ar/privacidad',
    turnstileSiteKey: '1x00000000000000000000AA',
  });
});

test('the booking config leaves the Turnstile site key out when it is unset or empty', () => {
  assert.ok(!('turnstileSiteKey' in storefrontBookingConfig('https://api.vibe.com.ar/api/v1', undefined)));
  assert.ok(!('turnstileSiteKey' in storefrontBookingConfig('https://api.vibe.com.ar/api/v1', '')));
});

test('the storefront CSP is report-only policy that keeps the directives the flow needs', () => {
  const directives = STOREFRONT_CSP_REPORT_ONLY.split('; ');
  assert.ok(directives.includes("frame-ancestors 'none'"));
  assert.ok(directives.includes("connect-src 'self' https://api.vibe.com.ar https://vibe.com.ar https://cloudflareinsights.com"));
  assert.ok(
    directives.includes(
      `script-src 'self' ${ASTRO_INLINE_SCRIPT_HASHES.join(' ')} https://static.cloudflareinsights.com https://challenges.cloudflare.com`,
    ),
  );
  assert.ok(directives.some((d) => d.startsWith('img-src ') && d.includes('https://*.tile.openstreetmap.org')));
});

test('the storefront CSP reports to the same-origin /_r/s endpoint, as the app does', () => {
  const directives = STOREFRONT_CSP_REPORT_ONLY.split('; ');
  assert.ok(directives.includes('report-uri /_r/s'));
  assert.ok(directives.includes('report-to csp-endpoint'));
  assert.equal(STOREFRONT_REPORTING_ENDPOINTS, 'csp-endpoint="https://vibe.com.ar/_r/s"');
});

test('the storefront CSP allows the Turnstile script and frame the confirm step loads', () => {
  const directives = STOREFRONT_CSP_REPORT_ONLY.split('; ');
  const scriptSrc = directives.find((d) => d.startsWith('script-src '));
  assert.ok(scriptSrc?.split(' ').includes('https://challenges.cloudflare.com'));
  assert.ok(directives.includes('frame-src https://challenges.cloudflare.com'));
});

// Astro 7.4 moved its runtime into @astrojs/runtime. Resolved from astro itself, so the
// hashes are checked against the copy astro renders, whatever version it depends on.
const astroRequire = createRequire(import.meta.resolve('astro'));
const astroRuntimeScript = async (path: string): Promise<string> =>
  (await import(pathToFileURL(astroRequire.resolve(`@astrojs/runtime/_internal/${path}`)).href)).default;
const astroIslandScript = await astroRuntimeScript('server/astro-island.prebuilt.js');
const loadDirectiveScript = await astroRuntimeScript('client/load.prebuilt.js');
const onlyDirectiveScript = await astroRuntimeScript('client/only.prebuilt.js');

// The islands on /c/<slug> need Astro's inline scripts. Hashed from Astro's own copies,
// so an upgrade that changes them fails here instead of in the browser.
test('the storefront CSP allows the inline scripts Astro writes for its islands', () => {
  const sha256 = (script: string) => `'sha256-${createHash('sha256').update(script).digest('base64')}'`;
  const scriptSrc = STOREFRONT_CSP_REPORT_ONLY.split('; ').find((d) => d.startsWith('script-src '));
  for (const script of [loadDirectiveScript, onlyDirectiveScript, astroIslandScript]) {
    assert.ok(scriptSrc?.split(' ').includes(sha256(script)), `script-src is missing ${sha256(script)}`);
  }
  assert.ok(!scriptSrc?.includes("'unsafe-inline'"));
});

test('the owner test complexes are noindex and declare no canonical', () => {
  assert.deepEqual(UNLISTED_COMPLEX_SLUGS, ['maximo-stodulsky', 'meta-review']);
  for (const slug of UNLISTED_COMPLEX_SLUGS) {
    // A trailing slash and a percent-encoded spelling reach the same page.
    for (const path of [`/c/${slug}`, `/c/${slug}/`, `/c/${slug.replace('-', '%2D')}`]) {
      for (const status of [200, 404, 410, 503]) {
        assert.equal(storefrontRobots(path, status), 'noindex', `${path} ${status}`);
      }
    }
    const canonical = `https://vibe.com.ar/c/${slug}`;
    assert.equal(pageCanonical({ canonical, robots: storefrontRobots(`/c/${slug}`) }), undefined);
  }
});

test('only the exact slug of a test complex is unlisted', () => {
  // Slugs are case sensitive: another case is another address, which the API answers with 404.
  for (const path of [
    '/c/meta',
    '/c/meta-review-2',
    '/c/the-meta-review',
    '/c/Meta-Review',
    '/c/maximo',
    '/c/afa',
    '/canchas/meta-review',
    '/c/meta-review%',
  ]) {
    assert.equal(isUnlistedComplexPath(path), false, path);
    assert.equal(storefrontRobots(path, 200), robotsDirective(200), path);
  }
});
