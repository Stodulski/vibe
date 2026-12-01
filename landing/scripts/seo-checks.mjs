/**
 * Checks the SEO gate (scripts/seo-gate.mjs) and the smoke test (tests/smoke.mjs) share:
 *
 * - placeholder data that must never reach the storefront: obvious junk words in a title or
 *   heading, and phone numbers made of one repeated digit run (+541111111111);
 * - JSON-LD dateModified values that disagree with the page's sitemap lastmod, which means
 *   src/data/page-dates.json was not regenerated and committed with the change.
 *
 * Pure: no network and no files, so node:test can run it.
 */

/** Words that only ever appear in test data. Matched as whole words, so "testeo" is not one. */
export const JUNK_WORDS = ['asdasd', 'asdf', 'qwerty', 'test', 'prueba'];

/* Which pages get an index entry is NOT a list anybody maintains. It used to be,
   and a hand-kept list is exactly the thing that goes stale the first time
   somebody adds a page and forgets this file: the page then exists, is indexable,
   and is missing from both the sitemap and llms.txt without anything failing.

   The page already declares it, in the one place that cannot disagree with what
   is served: its own robots meta. Anything that says noindex (404, /baja and the
   like) is out of the sitemap, llms.txt and the Markdown twins; everything else is in. */
export const esIndexable = html => !/<meta[^>]*\bname="robots"[^>]*\bcontent="[^"]*noindex/i.test(html)
  && !/<meta[^>]*\bcontent="[^"]*noindex[^"]*"[^>]*\bname="robots"/i.test(html);

const JUNK = new RegExp(`(^|[^\\p{L}\\p{N}])(${JUNK_WORDS.join('|')})(?=$|[^\\p{L}\\p{N}])`, 'iu');

/** The placeholder word in the text, lowercased, or null. */
export function junkWordIn(text) {
  const match = String(text).match(JUNK);
  return match ? match[2].toLowerCase() : null;
}

/** A phone with 8 or more identical digits in a row, like +541111111111, is placeholder data. */
export function placeholderPhone(phone) {
  const digits = String(phone).replace(/\D/g, '');
  if (digits === '') return false;
  return /(\d)\1{7,}/.test(digits);
}

const tagText = (html, re) => (html.match(re)?.[1] ?? '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim();

/**
 * The placeholder problems of one rendered page: junk words in its <title> and <h1>, and
 * placeholder numbers in its WhatsApp or tel: links. One message per word or number.
 */
export function placeholderProblemsInHtml(html) {
  const problems = [];
  const title = tagText(html, /<title[^>]*>([\s\S]*?)<\/title>/i);
  const h1 = tagText(html, /<h1[^>]*>([\s\S]*?)<\/h1>/i);
  for (const [where, text] of [['el título', title], ['el H1', h1]]) {
    const word = junkWordIn(text);
    if (word) problems.push(`placeholder "${word}" en ${where}: ${text}`);
  }
  for (const match of String(html).matchAll(/(?:wa\.me\/|tel:)\+?([\d\s()-]+)/g)) {
    if (placeholderPhone(match[1])) problems.push(`teléfono placeholder ${match[1].trim()}`);
  }
  return problems;
}

/**
 * JSON-LD dates that disagree with the sitemap, for the routes whose dateModified comes from
 * page-dates.json. Any other route is not compared: a guide's date is its own.
 */
export function dateDriftProblems({ jsonLd, sitemap, routes }) {
  const problems = [];
  for (const route of routes) {
    const shown = jsonLd.get(route);
    const listed = sitemap.get(route);
    if (shown === undefined || listed === undefined || shown === listed) continue;
    problems.push(
      `${route}: la fecha del JSON-LD es ${shown} y el sitemap dice ${listed}. ` +
        'Corré `pnpm build` y commiteá src/data/page-dates.json.',
    );
  }
  return problems;
}

/* ------------------------------------------------- fichas: complejos y ciudades */

/**
 * Que tipo de pagina es una ruta. Las fichas (la pagina de un complejo, /c/<slug>, y
 * la de una ciudad, /canchas/<ciudad>) salen todas de una plantilla y su texto es el
 * dato que cargo cada dueno: el minimo de palabras y el solapamiento de vocabulario,
 * pensados para guias y tutoriales, en ellas solo miden la plantilla. Una ficha se
 * juzga por sus datos, como una ficha de negocio en Google: ver fichaProblems.
 */
export function pageKind(route) {
  if (/^\/c\/[^/]+$/.test(route)) return 'ficha';
  if (/^\/canchas\/[^/]+$/.test(route)) return 'hub';
  return 'contenido';
}

const texto = (valor) => (typeof valor === 'string' ? valor.trim() : '');

/**
 * Lo que una ficha indexable tiene que declarar en su JSON-LD. La de un complejo, el
 * lugar (SportsActivityLocation) con su nombre y la localidad de su direccion: es lo
 * que la identifica. La de una ciudad, la lista de complejos (CollectionPage con su
 * ItemList). Devuelve los problemas, vacio si esta bien.
 */
export function fichaProblems(kind, bloques) {
  if (kind === 'ficha') {
    const lugar = bloques.find((b) => b?.['@type'] === 'SportsActivityLocation');
    if (!lugar || !texto(lugar.name) || !texto(lugar.address?.addressLocality)) {
      return ['la ficha del complejo no declara su lugar (SportsActivityLocation) con nombre y localidad'];
    }
    return [];
  }
  if (kind === 'hub') {
    const coleccion = bloques.find((b) => b?.['@type'] === 'CollectionPage');
    if (coleccion?.mainEntity?.['@type'] !== 'ItemList') {
      return ['la ficha de la ciudad no declara su lista de complejos (CollectionPage con ItemList)'];
    }
    return [];
  }
  return [];
}
