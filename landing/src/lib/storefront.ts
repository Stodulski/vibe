/**
 * Storefront switches shared by the pages the landing serves from the server.
 *
 * The landing is the only origin of the public pages, so they are indexable. The meta
 * robots tag, the X-Robots-Tag header and the sitemap entries all read this one
 * constant; set it to false to take the storefront out of search.
 */
export const STOREFRONT_INDEXABLE = true;

/** Public origin of the storefront, used for canonical and JSON-LD URLs. */
export const STOREFRONT_ORIGIN = 'https://vibe.com.ar';

/**
 * The robots directive for a response with this status. Error answers are never
 * indexed, whatever the switch says. A 410 is the final answer for a deleted complex, not
 * an error to retry: it carries no noindex of its own, so it follows the switch like a
 * live page (the 410 status is what takes it out of search).
 */
export function robotsDirective(status = 200): string {
  const answersWithPage = status < 400 || status === 410;
  return STOREFRONT_INDEXABLE && answersWithPage ? 'index, follow' : 'noindex';
}

/**
 * Complexes that answer like any other but stay out of search: the owner's test
 * accounts. Their page is noindex and the storefront sitemap leaves them out; both read
 * this list, so they cannot disagree. They are not blocked in robots.txt, because a
 * crawler has to fetch a page to see its noindex.
 */
export const UNLISTED_COMPLEX_SLUGS: readonly string[] = ['maximo-stodulsky', 'meta-review'];

const COMPLEX_PATH = /^\/c\/([^/]+)\/?$/;

/**
 * Whether this path is the page of an unlisted complex. The slug is compared exactly, as
 * the API reads it: percent-encoding names the same page, another case does not.
 */
export function isUnlistedComplexPath(pathname: string): boolean {
  const segment = COMPLEX_PATH.exec(pathname)?.[1];
  if (segment === undefined) return false;
  try {
    return UNLISTED_COMPLEX_SLUGS.includes(decodeURIComponent(segment));
  } catch {
    return false; // a malformed escape names no complex
  }
}

/**
 * A booking step: /c/<slug>/book and everything under it, the sign-up page of an
 * open-play event (/c/<slug>/events/<id>) and the page of a tournament
 * (/c/<slug>/tournaments/<id>), which the checkout returns to with one person's
 * state in its query.
 */
const BOOK_PATH = /^\/c\/[^/]+\/(?:book|events|tournaments)(?:\/|$)/;

export function isBookPath(pathname: string): boolean {
  return BOOK_PATH.test(pathname);
}

/**
 * The robots directive for a response on this path. Booking steps are private to one
 * visitor and never indexable, whatever the switch says; neither is the page of an
 * unlisted complex. Everything else follows the switch and the status.
 */
export function storefrontRobots(pathname: string, status = 200): string {
  return isBookPath(pathname) || isUnlistedComplexPath(pathname) ? 'noindex' : robotsDirective(status);
}

/** The description the app ships in index.html, for pages with no complex of their own. */
export const DEFAULT_DESCRIPTION = 'Reservar canchas de pádel, tenis y fútbol de forma rápida y segura.';

/**
 * The site's default share image (1200x630), used when a page has no picture of its own.
 * The app logo is 300x300 and is not a share image.
 */
export const DEFAULT_SHARE_IMAGE = 'https://vibe.com.ar/og-image.png';

/**
 * The config the booking entries run with on the storefront. The API base is absolute,
 * and the privacy link points at this origin's /privacidad. The Turnstile site key
 * (PUBLIC_TURNSTILE_SITE_KEY) is passed only when set: without it the complex page runs
 * no challenge and the slot hold carries no token.
 *
 * It carries no `reportError`: island props are serialized to JSON, which drops functions.
 * The storefront's islands (components/booking/StorefrontIslands.tsx) add it in the browser.
 */
export function storefrontBookingConfig(apiBaseUrl: string, turnstileSiteKey?: string) {
  return {
    apiBaseUrl,
    publicSiteUrl: STOREFRONT_ORIGIN,
    privacyUrl: `${STOREFRONT_ORIGIN}/privacidad`,
    ...(turnstileSiteKey ? { turnstileSiteKey } : {}),
  };
}

/**
 * The inline scripts Astro writes into a page with islands: the `client:load` and
 * `client:only` directive loaders and the `<astro-island>` element. They are the same
 * bytes on every page, so script-src allows them by hash instead of 'unsafe-inline'.
 * An Astro upgrade can change them; tests/storefront.test.ts hashes Astro's own copies
 * and fails until these are updated.
 */
export const ASTRO_INLINE_SCRIPT_HASHES = [
  "'sha256-1BvDVWLr3QCC20uHhUDi27eDFVJpk1uMQJGIWKUks2I='",
  "'sha256-Y8t0ntteBwH+PqGKUyjWW3CAk+BNJKSoQc0xZ68FjhM='",
  "'sha256-xKBggZ2csD5Lp4tQr9izOLUTCZc1Nf4gged/rUHQ2+Y='",
];

/**
 * The storefront's Content-Security-Policy, Report-Only first. It mirrors the app's
 * policy (frontend/vercel.json) without *.r2.cloudflarestorage.com in connect-src: uploads
 * live in the owner panel. Violations go to /_r/s (report-uri and report-to), which
 * vercel.json rewrites to the app's Sentry intake, as the app does. Error reports go to the
 * same-origin tunnel /_r/e, so connect-src 'self' covers them, and the lazily loaded Sentry
 * chunk is a same-origin script under script-src 'self'.
 * `style-src 'unsafe-inline'` stays because React sets inline styles, and frame-ancestors
 * is kept in the header, where it applies (a meta tag cannot set it).
 * challenges.cloudflare.com is allowed in script-src and frame-src, as in the app: the
 * complex page loads the Turnstile widget when PUBLIC_TURNSTILE_SITE_KEY is set.
 */
export const STOREFRONT_CSP_REPORT_ONLY = [
  "default-src 'self'",
  "base-uri 'self'",
  "object-src 'none'",
  "frame-ancestors 'none'",
  "form-action 'self'",
  `script-src 'self' ${ASTRO_INLINE_SCRIPT_HASHES.join(' ')} https://static.cloudflareinsights.com https://challenges.cloudflare.com`,
  "style-src 'self' 'unsafe-inline'",
  "font-src 'self'",
  'frame-src https://challenges.cloudflare.com',
  "img-src 'self' data: https://*.tile.openstreetmap.org https://*.r2.dev https://*.vibe.com.ar",
  "connect-src 'self' https://api.vibe.com.ar https://vibe.com.ar https://cloudflareinsights.com",
  "worker-src 'self' blob:",
  "manifest-src 'self'",
  "report-uri /_r/s",
  "report-to csp-endpoint",
].join('; ');

/**
 * The Reporting API group that `report-to csp-endpoint` names. It is sent as a header
 * on the storefront responses only, so the static pages' headers do not change. The
 * endpoint is this site's /_r/s, which vercel.json rewrites to the app's Sentry intake.
 */
export const STOREFRONT_REPORTING_ENDPOINTS = 'csp-endpoint="https://vibe.com.ar/_r/s"';
