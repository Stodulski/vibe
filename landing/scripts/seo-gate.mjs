/**
 * La puerta SEO. Misma checklist, dos momentos.
 *
 *   node scripts/seo-gate.mjs --dist                    antes de deployar
 *   node scripts/seo-gate.mjs --url https://vibe.com.ar despues de deployar
 *
 * Son dos modos y no dos scripts porque la checklist es la misma: lo unico que
 * cambia es de donde sale el HTML. Y esa diferencia es justamente el punto.
 *
 * `--dist` mira lo que el build produjo. `--url` mira lo que el servidor
 * efectivamente devuelve, que no siempre es lo mismo: headers que pisan el
 * robots meta, un rewrite, una redireccion, una CDN sirviendo una version vieja.
 * Un gate que solo mira el codigo fuente aprueba cosas que en produccion estan
 * rotas.
 *
 * Sale con codigo 1 si algo no pasa. Nada de "warnings" que se aprenden a
 * ignorar: si esta en la lista es porque bloquea.
 *
 * Y bloquea de verdad: el modo --dist corre dentro del buildCommand de Vercel
 * (ver vercel.json), asi que una pagina que no pasa rompe el build y no llega a
 * produccion. Antes vivia en un script suelto que nadie estaba obligado a
 * correr, o sea que era una sugerencia con nombre de puerta.
 *
 * La contracara hay que tenerla presente: un bug ACA bloquea todos los deploys,
 * incluido el que vendria a arreglarlo. Si eso pasa, la salida es sacar el
 * `&& npm run seo:gate` del buildCommand, deployar el arreglo, y volverlo a
 * poner. No agregar excepciones adentro de las reglas.
 */
import { readFile, readdir } from 'node:fs/promises';
import { spawnSync } from 'node:child_process';
import { join, relative } from 'node:path';
import { serpWidth, SERP } from '../src/lib/serp-width.ts';
import { dateDriftProblems, fichaProblems, junkWordIn, pageKind, placeholderProblemsInHtml } from './seo-checks.mjs';

const DIST = new URL('../dist/', import.meta.url).pathname;
const SITE = 'https://vibe.com.ar';
const LLMS_STATIC = new URL('../src/data/llms-static.json', import.meta.url).pathname;

/* ------------------------------------------------------------------ reglas */

/** Menos que esto no es una pagina, es un placeholder. */
const MINIMO_DE_PALABRAS = 150;

/** Dos paginas que comparten mas que esto de su texto compiten entre si. */
const MAXIMO_DE_SOLAPAMIENTO = 0.6;

/* Google corta el title alrededor de los 600px y la description alrededor de
   los 920px. El largo en caracteres agarra los casos groseros (un title de 30 y
   uno de 120 son los dos un problema); el ancho en pixeles, que mide
   src/lib/serp-width.ts, agarra el que entra en caracteres pero Google igual corta. */
const TITLE = { min: 20, max: 60 };
const DESCRIPTION = { min: 70, max: 165 };

/* ------------------------------------------------------------------ helpers */

const problemas = [];
const notas = [];
const fallar = (ruta, msg) => problemas.push({ ruta, msg });

/** El texto como lo lee Google, con las entidades del HTML resueltas. */
const sinEntidades = (texto) => texto
  .replace(/&quot;/g, '"').replace(/&#0?39;/g, "'").replace(/&lt;/g, '<').replace(/&gt;/g, '>')
  .replace(/&amp;/g, '&');

/** Falla si el texto no entra en el ancho que Google muestra en el resultado. */
function revisarAncho(ruta, que, texto, { px, max }) {
  const ancho = serpWidth(sinEntidades(texto), px);
  if (ancho > max) fallar(ruta, `${que} mide ${ancho}px en el resultado de Google (se corta pasados los ${max}px)`);
}

const atributo = (html, re) => (html.match(re)?.[1] ?? '').trim();

const sinTags = (html) => html
  .replace(/<(script|style|noscript|svg)[^>]*>[\s\S]*?<\/\1>/gi, ' ')
  .replace(/<[^>]+>/g, ' ')
  .replace(/&[a-z]+;/gi, ' ')
  .replace(/\s+/g, ' ')
  .trim();

/** El <body>, para no contar el <head> como contenido. */
const cuerpo = (html) => atributo(html, /<body[^>]*>([\s\S]*)<\/body>/i) || html;

/**
 * Solo el contenido propio de la pagina: <main>, sin nav ni footer.
 *
 * Comparar paginas con el chrome adentro da falsos positivos garantizados. Nav,
 * footer y CTA son identicos en todo el sitio, asi que dos paginas que no tienen
 * nada que ver ya arrancan compartiendo cien palabras. Un gate que grita cuando
 * no pasa nada es un gate que se aprende a ignorar.
 */
const propio = (html) => {
  const main = atributo(html, /<main[^>]*>([\s\S]*?)<\/main>/i);
  return main || cuerpo(html).replace(/<(nav|footer)[^>]*>[\s\S]*?<\/\1>/gi, ' ');
};

function meta(html, nombre) {
  /* Astro emite los atributos alfabeticamente, asi que `content` cae antes que
     `name`. Se buscan los dos ordenes. */
  return atributo(html, new RegExp(`<meta[^>]*\\bcontent="([^"]*)"[^>]*\\bname="${nombre}"`, 'i'))
    || atributo(html, new RegExp(`<meta[^>]*\\bname="${nombre}"[^>]*\\bcontent="([^"]*)"`, 'i'));
}

const headings = (html, n) => [...html.matchAll(new RegExp(`<h${n}[^>]*>([\\s\\S]*?)</h${n}>`, 'gi'))]
  .map(m => sinTags(m[1]));

/** Enlaces internos, normalizados a ruta. */
function enlacesInternos(html) {
  const hrefs = [...cuerpo(html).matchAll(/<a[^>]*\bhref="([^"]+)"/gi)].map(m => m[1]);
  return [...new Set(hrefs
    .map(h => h.startsWith(SITE) ? h.slice(SITE.length) : h)
    .filter(h => h.startsWith('/') && !h.startsWith('//'))
    .map(h => h.split('#')[0].split('?')[0])
    .map(h => h.replace(/\/+$/, '') || '/')
    .filter(Boolean))];
}

const esIndexable = (html) => {
  const r = meta(html, 'robots');
  return !/noindex/i.test(r);
};

/* Las etiquetas <link> y su atributo, en cualquier orden: Astro los emite
   alfabeticamente, pero la regla no tiene que depender de eso. */
const etiquetas = (html, tag) => html.match(new RegExp(`<${tag}\\b[^>]*>`, 'gi')) || [];
const atributoDeEtiqueta = (tag, nombre) => tag.match(new RegExp(`\\b${nombre}="([^"]*)"`, 'i'))?.[1];

/** Los bloques JSON-LD de la pagina, ya parseados. `null` si no parsean. */
const bloquesJsonLd = (html) => [...html.matchAll(/<script[^>]*type="application\/ld\+json"[^>]*>([\s\S]*?)<\/script>/gi)]
  .map(m => {
    try { return JSON.parse(m[1]); } catch { return null; }
  });

/**
 * Cuanto se pisan dos paginas, por Jaccard sobre su vocabulario propio.
 *
 * Jaccard y no "cuanto de la chica esta en la grande": esa segunda medida da
 * casi 1 siempre que una pagina sea corta, asi que un indice de dos lineas
 * apareceria canibalizando a la guia que lista. Que es exactamente lo contrario
 * de lo que pasa: el indice existe PARA mandar a la guia.
 *
 * Canibalizar es que dos paginas peleen por la misma intencion, y eso solo
 * puede pasar entre dos paginas que dicen mas o menos lo mismo con mas o menos
 * el mismo peso. Jaccard captura eso y el hub/hijo no.
 */
function solapamiento(a, b) {
  const bolsa = t => new Set(t.toLowerCase().match(/[a-záéíóúñü]{4,}/g) || []);
  const A = bolsa(a), B = bolsa(b);
  if (!A.size || !B.size) return 0;
  let comunes = 0;
  for (const w of A) if (B.has(w)) comunes++;
  return comunes / (A.size + B.size - comunes);
}

/* ------------------------------------------------------------- recoleccion */

async function htmlsDeDist(dir = DIST) {
  const out = [];
  for (const e of await readdir(dir, { withFileTypes: true })) {
    const full = join(dir, e.name);
    if (e.isDirectory()) out.push(...await htmlsDeDist(full));
    else if (e.name.endsWith('.html')) out.push(full);
  }
  return out;
}

function rutaDe(archivo) {
  const rel = relative(DIST, archivo).replace(/\\/g, '/');
  if (rel === 'index.html') return '/';
  return '/' + rel.replace(/\/index\.html$/, '').replace(/\.html$/, '');
}

async function leerDist() {
  const paginas = new Map();
  for (const f of await htmlsDeDist()) {
    paginas.set(rutaDe(f), { html: await readFile(f, 'utf8'), estado: 200, headers: {} });
  }
  const sitemap = await readFile(join(DIST, 'sitemap.xml'), 'utf8').catch(() => '');
  /* Los gemelos en Markdown quedan planos en la raiz de dist, uno por pagina. */
  const mds = new Set((await readdir(DIST)).filter(n => n.endsWith('.md')));
  return { paginas, sitemap, mds };
}

/* Todos los sitemaps que declara robots.txt, no solo sitemap.xml: los complejos y
   las ciudades viven en sitemap-storefront.xml, y leyendo uno solo cada una de esas
   paginas salia como "indexable y no esta en el sitemap". */
async function leerSitemaps(base) {
  const robots = await (await fetch(`${base}/robots.txt`)).text();
  const urls = [...robots.matchAll(/^Sitemap:\s*(\S+)/gim)].map(m => m[1]);
  if (urls.length === 0) urls.push(`${base}/sitemap.xml`);
  const xmls = await Promise.all(urls.map(async url => (await fetch(url)).text()));
  return xmls.join('\n');
}

async function leerProduccion(base) {
  const sitemap = await leerSitemaps(base);
  const enSitemap = [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)]
    .map(m => m[1].replace(base, '').replace(/\/+$/, '') || '/');

  /* El sitemap solo trae lo indexable. Las paginas noindex tambien hay que
     mirarlas: son justamente donde un robots mal puesto no se nota. Se llega a
     ellas siguiendo los enlaces de las que si estan. */
  const paginas = new Map();
  const pendientes = [...new Set([...enSitemap, '/'])];

  while (pendientes.length) {
    const ruta = pendientes.shift();
    if (paginas.has(ruta)) continue;
    const res = await fetch(`${base}${ruta === '/' ? '/' : ruta}`, { redirect: 'manual' });
    /* Un enlace a una captura o a un JSON no es una pagina: no tiene title ni H1 que
       revisar, y tratarlo como una llenaba el reporte de cientos de falsos rechazos. */
    const tipo = res.headers.get('content-type') ?? '';
    if (res.status < 300 && !tipo.includes('text/html')) continue;
    const html = res.status < 300 ? await res.text() : '';
    paginas.set(ruta, {
      html,
      estado: res.status,
      headers: Object.fromEntries(res.headers),
    });
    if (html) for (const h of enlacesInternos(html)) {
      if (!paginas.has(h) && !pendientes.includes(h)) pendientes.push(h);
    }
  }
  return { paginas, sitemap };
}

/* ---------------------------------------------------------------- la puerta */

function revisar({ paginas, sitemap, mds }, modo) {
  const enSitemap = new Set([...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)]
    .map(m => m[1].replace(SITE, '').replace(/\/+$/, '') || '/'));
  /* La <loc> tal cual la escribio el sitemap, por ruta: el canonical tiene que ser esa misma cadena. */
  const locPorRuta = new Map([...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)]
    .map(m => [m[1].replace(SITE, '').replace(/\/+$/, '') || '/', m[1]]));

  const titulos = new Map();
  const descripciones = new Map();
  const textos = new Map();
  const enlazadaDesde = new Map();

  for (const [ruta, p] of paginas) {
    if (p.estado !== 200) {
      fallar(ruta, `responde ${p.estado}, no 200`);
      continue;
    }
    /* --- datos de prueba: ni titulo, ni H1, ni telefono de prueba llegan al publico --- */
    for (const msg of placeholderProblemsInHtml(p.html)) fallar(ruta, msg);
    for (const destino of enlacesInternos(p.html)) {
      if (destino === ruta) continue;
      if (!enlazadaDesde.has(destino)) enlazadaDesde.set(destino, []);
      enlazadaDesde.get(destino).push(ruta);
    }
  }

  for (const [ruta, p] of paginas) {
    if (p.estado !== 200) continue;
    const { html } = p;
    const indexable = esIndexable(html);

    /* --- title --- */
    const title = atributo(html, /<title[^>]*>([\s\S]*?)<\/title>/i);
    if (!title) fallar(ruta, 'no tiene <title>');
    else {
      if (titulos.has(title)) fallar(ruta, `repite el title de ${titulos.get(title)}`);
      else titulos.set(title, ruta);
      if (title.length < TITLE.min || title.length > TITLE.max) {
        fallar(ruta, `el title mide ${title.length} caracteres (se espera entre ${TITLE.min} y ${TITLE.max})`);
      }
      revisarAncho(ruta, 'el title', title, SERP.title);
    }

    /* --- meta description --- */
    const desc = meta(html, 'description');
    if (!desc) fallar(ruta, 'no tiene meta description');
    else {
      if (descripciones.has(desc)) fallar(ruta, `repite la description de ${descripciones.get(desc)}`);
      else descripciones.set(desc, ruta);
      if (desc.length < DESCRIPTION.min || desc.length > DESCRIPTION.max) {
        fallar(ruta, `la description mide ${desc.length} caracteres (se espera entre ${DESCRIPTION.min} y ${DESCRIPTION.max})`);
      }
      revisarAncho(ruta, 'la description', desc, SERP.description);
    }

    /* --- H1 --- */
    const h1 = headings(html, 1);
    if (h1.length === 0) fallar(ruta, 'no tiene H1');
    else if (h1.length > 1) fallar(ruta, `tiene ${h1.length} H1: ${h1.join(' | ')}`);

    /* --- canonical --- */
    const canonicalTag = etiquetas(html, 'link').find(t => /\brel="canonical"/i.test(t));
    const canonical = canonicalTag ? atributoDeEtiqueta(canonicalTag, 'href') : undefined;
    if (indexable && !canonical) fallar(ruta, 'no tiene canonical');
    /* Una pagina que no se indexa no se presenta como la version canonica de nada:
       un 404 con canonical propio le pide a Google que indexe esa URL. */
    if (!indexable && canonical) {
      fallar(ruta, `es noindex y declara canonical (${canonical}): le pide a Google indexar esa URL`);
    }
    if (indexable && canonical) {
      if (!canonical.startsWith('http')) fallar(ruta, `el canonical es relativo: ${canonical}`);
      const esperado = `${SITE}${ruta === '/' ? '' : ruta}`;
      if (canonical.replace(/\/$/, '') !== esperado.replace(/\/$/, '')) {
        fallar(ruta, `el canonical apunta a ${canonical} y no a si misma`);
      }
      /* Canonical y sitemap son la misma cadena, no dos formas de la misma URL. */
      const loc = locPorRuta.get(ruta);
      if (loc && canonical !== loc) fallar(ruta, `el canonical es ${canonical} y el sitemap dice ${loc}`);
    }

    /* --- robots --- */
    if (!meta(html, 'robots')) fallar(ruta, 'no declara meta robots');
    /* En produccion, un header puede pisar el meta sin que se note en la fuente. */
    const header = p.headers['x-robots-tag'] || '';
    if (indexable && /noindex/i.test(header)) {
      fallar(ruta, `el meta dice index pero el header X-Robots-Tag dice "${header}"`);
    }

    /* --- idioma y alternativas --- */
    /* Un sitio en un solo idioma no declara hreflang: los tres apuntaban a la misma URL. */
    const hreflang = etiquetas(html, 'link').filter(t => /\bhreflang=/i.test(t));
    if (hreflang.length) fallar(ruta, `declara ${hreflang.length} hreflang: el sitio es de un solo idioma`);

    /* El gemelo en Markdown tiene que apuntar al .md, no a la propia pagina HTML. */
    for (const tag of etiquetas(html, 'link').filter(t => /\btype="text\/markdown"/i.test(t))) {
      const href = atributoDeEtiqueta(tag, 'href') || '';
      if (!/^https:\/\/vibe\.com\.ar\/[^/]+\.md$/.test(href)) {
        fallar(ruta, `el alternate markdown apunta a ${href || '(vacío)'}, que no es un .md de la raíz`);
      } else if (mds && !mds.has(href.split('/').pop())) {
        fallar(ruta, `el alternate markdown apunta a ${href} y ese archivo no está en dist`);
      }
    }

    /* --- JSON-LD --- */
    for (const bloque of bloquesJsonLd(html)) {
      if (bloque === null) {
        fallar(ruta, 'un bloque JSON-LD no parsea');
        continue;
      }
      /* Article sin image no entra a los rich results de articulo: Google la pide. */
      if (bloque['@type'] === 'Article' && !/^https:\/\//.test(String(bloque.image ?? ''))) {
        fallar(ruta, 'Article sin image absoluta: Google la pide para Article');
      }
      if (bloque['@type'] === 'HowTo') fallar(ruta, 'declara HowTo: Google retiró ese rich result');
    }

    /* --- sitemap coherente con indexabilidad --- */
    const clave = ruta === '/' ? '/' : ruta;
    if (indexable && !enSitemap.has(clave)) fallar(ruta, 'es indexable y no esta en el sitemap');
    if (!indexable && enSitemap.has(clave)) fallar(ruta, 'es noindex y esta en el sitemap');

    /* --- contenido --- */
    const texto = sinTags(propio(html));
    textos.set(ruta, texto);
    const palabras = texto.split(/\s+/).filter(Boolean).length;
    /* Una ficha (complejo o ciudad) se juzga por sus datos, no por su largo: ver pageKind. */
    const tipo = pageKind(ruta);
    if (indexable && tipo === 'contenido' && palabras < MINIMO_DE_PALABRAS) {
      fallar(ruta, `tiene ${palabras} palabras, menos del minimo de ${MINIMO_DE_PALABRAS}`);
    }
    if (indexable) for (const msg of fichaProblems(tipo, bloquesJsonLd(html))) fallar(ruta, msg);

    /* --- huerfanas --- */
    if (indexable && ruta !== '/' && !(enlazadaDesde.get(ruta) || []).length) {
      fallar(ruta, 'es indexable y no la enlaza ninguna otra pagina');
    }
  }

  /* --- URLs de prueba en el sitemap: un slug de prueba tambien es placeholder --- */
  for (const [, loc] of sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)) {
    const word = junkWordIn(loc);
    if (word) fallar(loc, `el sitemap lista una URL de prueba ("${word}")`);
  }

  /* --- fechas: el JSON-LD de estas paginas sale de page-dates.json, igual que su lastmod.
     Si no coinciden, page-dates.json no se regenero con el cambio. Las guias y los
     tutoriales llevan su propia fecha y no se comparan aca. --- */
  const FECHAS_DE_PAGINA = ['/', '/privacidad', '/terminos', '/guias'];
  const lastmod = new Map([...sitemap.matchAll(/<url>\s*<loc>([^<]+)<\/loc>\s*<lastmod>([^<]+)<\/lastmod>/g)]
    .map(([, loc, fecha]) => [loc.replace(SITE, '').replace(/\/+$/, '') || '/', fecha.trim()]));
  const jsonLd = new Map();
  for (const ruta of FECHAS_DE_PAGINA) {
    const p = paginas.get(ruta);
    if (!p || p.estado !== 200) continue;
    const bloque = bloquesJsonLd(p.html).find(b => typeof b?.dateModified === 'string' && b['@type'] !== 'WebSite');
    if (bloque) jsonLd.set(ruta, bloque.dateModified);
  }
  for (const msg of dateDriftProblems({ jsonLd, sitemap: lastmod, routes: FECHAS_DE_PAGINA })) fallar('sitemap', msg);

  /* --- canibalizacion --- */
  const indexables = [...paginas.entries()]
    .filter(([r, p]) => p.estado === 200 && esIndexable(p.html) && textos.has(r))
    .map(([r]) => r);
  for (let i = 0; i < indexables.length; i++) {
    for (let j = i + 1; j < indexables.length; j++) {
      /* Dos fichas del mismo tipo comparten la plantilla, no la intencion: cada una es
         otro complejo u otra ciudad. Contra una guia, en cambio, si se comparan. */
      const tipo = pageKind(indexables[i]);
      if (tipo !== 'contenido' && tipo === pageKind(indexables[j])) continue;
      const s = solapamiento(textos.get(indexables[i]), textos.get(indexables[j]));
      if (s > MAXIMO_DE_SOLAPAMIENTO) {
        fallar(indexables[i], `comparte ${(s * 100).toFixed(0)}% de su vocabulario con ${indexables[j]}: compiten por la misma intencion`);
      }
    }
  }

  notas.push(`${paginas.size} paginas revisadas en modo ${modo}`);
  /* En produccion se llega por sitemap y enlaces, asi que una pagina noindex a
     la que no enlaza nadie queda afuera. Se dice, en vez de dejar creer que la
     cobertura fue total. */
  if (modo.startsWith('produccion')) {
    notas.push('en este modo no se alcanzan las paginas noindex sin enlaces entrantes; para esas, usar --dist');
  }
  notas.push(`${indexables.length} indexables: ${indexables.sort().join(', ')}`);
}

/* -------------------------------------------------------------------- main */

const args = process.argv.slice(2);
const url = args.includes('--url') ? args[args.indexOf('--url') + 1] : null;

if (!url && !args.includes('--dist')) {
  console.error('Uso: node scripts/seo-gate.mjs --dist | --url https://vibe.com.ar');
  process.exit(2);
}

const datos = url ? await leerProduccion(url.replace(/\/$/, '')) : await leerDist();
revisar(datos, url ? `produccion (${url})` : 'dist');

/* --- llms.txt: /llms.txt lo arma la funcion con src/data/llms-static.json, que el build
   reescribe desde las paginas. Lo que se bundlea es el JSON commiteado, de antes del build;
   si el build lo cambio, este deploy sirve el indice viejo. Por eso se compara contra HEAD.
   Sin git no hay contra que comparar: se avisa y no se bloquea. --- */
if (!url) {
  const llms = spawnSync('git', ['diff', '--quiet', 'HEAD', '--', LLMS_STATIC], {
    cwd: new URL('..', import.meta.url).pathname,
    stdio: 'ignore',
  });
  if (llms.status === 1) {
    fallar('src/data/llms-static.json', 'el build regenero el JSON de llms.txt y no coincide con el commiteado. ' +
      'Commiteá el archivo que dejo `pnpm build`; sin eso, /llms.txt sirve el indice viejo.');
  } else if (llms.status !== 0) {
    notas.push('llms-static.json no se pudo comparar con git (no es un checkout); se omite esa regla');
  }
}

notas.forEach(n => console.log(`  ${n}`));

if (problemas.length) {
  console.error(`\nLa puerta SEO rechaza ${problemas.length} cosa(s):\n`);
  for (const { ruta, msg } of problemas) console.error(`  ${ruta}\n    ${msg}`);
  console.error('\nNinguna de estas es opcional. Si alguna deberia serlo, hay que discutir la');
  console.error('regla en scripts/seo-gate.mjs, no dejarla pasar en silencio.');
  process.exit(1);
}

console.log('\nLa puerta SEO pasa.');
