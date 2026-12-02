/**
 * Head copy of the complex page. The title and description name what the complex
 * offers and where, so the query "canchas de <deporte> en <ciudad>" finds the page. The
 * page passes in the labels it looked up, so this module has no package imports and
 * node:test can run it.
 */
import { STOREFRONT_ORIGIN } from './storefront.ts';
import { cutToSnippet, fitsSnippet, joinSpanish, jsonLdScript, normalizeText } from './copy.ts';
import { SHARE_IMAGE_HEIGHT, SHARE_IMAGE_WIDTH, shareImageUrl } from './complex-share.ts';

export { joinSpanish, jsonLdScript };

const APP_NAME = 'Vibe';
/** Caps how many sports and services the copy names. */
const MAX_DESCRIPTION_SPORTS = 3;
const MAX_DESCRIPTION_SERVICES = 3;
/** The title keeps the sports only while it stays within this many characters. */
const TITLE_MAX = 60;
/** The meta description stays within this many characters. */
const DESCRIPTION_MAX = 155;

export interface ComplexHeadInput {
  slug: string;
  name: string;
  city: string;
  /** Street address; the description names it so address searches match. */
  address?: string | null | undefined;
  /** The province, which the generated share image draws next to the city. */
  province?: string | null | undefined;
  /** Spanish labels of the active courts' sports, unique, in order. */
  sports: readonly string[];
  /** Spanish labels of the complex's known amenities, in order. */
  services: readonly string[];
  /** The complex's own picture: its cover, else its logo. */
  ownImage?: string | null | undefined;
}

export interface ComplexHead {
  title: string;
  description: string;
  canonical: string;
  /** The complex's own picture when it has one, else the generated card of the complex. */
  image: string;
  /** Set only for the generated card, whose size and text this module knows. */
  imageWidth: number | null;
  imageHeight: number | null;
  imageAlt: string | null;
  locale: 'es_AR';
}

export function complexCanonical(slug: string): string {
  return `${STOREFRONT_ORIGIN}/c/${encodeURIComponent(slug)}`;
}

/**
 * "{Complex}: canchas de {sports} en {City} | Vibe". When that is over 60 characters the
 * top sport alone is named; when that still does not fit, or there is no city or no
 * sport, the title is the generic "{Complex} en {City} - Reservá tu cancha | Vibe". Every
 * step keeps the 60-character limit Google cuts at: the generic copy drops the city when
 * it does not fit, and at last the title is only "{Complex} | Vibe".
 */
function complexTitle(name: string, city: string, sports: readonly string[]): string {
  const generic = genericTitle(name, city);
  if (!city || sports.length === 0) return generic;

  const full = `${name}: canchas de ${joinSpanish(sports)} en ${city} | ${APP_NAME}`;
  if (full.length <= TITLE_MAX) return full;

  const top = `${name}: canchas de ${sports[0]} en ${city} | ${APP_NAME}`;
  return top.length <= TITLE_MAX ? top : generic;
}

function genericTitle(name: string, city: string): string {
  const candidates = [
    ...(city ? [`${name} en ${city} - Reservá tu cancha | ${APP_NAME}`] : []),
    `${name} - Reservá tu cancha | ${APP_NAME}`,
  ];
  return candidates.find((title) => title.length <= TITLE_MAX) ?? `${name} | ${APP_NAME}`;
}

/** The alt text of the generated card: the complex, its city and the sports it has courts for. */
function shareImageAlt(name: string, city: string, sports: readonly string[]): string {
  const where = city ? `${name} en ${city}` : name;
  if (sports.length === 0) return `${where}. Reservá tu cancha en Vibe.`;
  return `${where}. Canchas de ${joinSpanish(sports.map((sport) => sport.toLowerCase()))}.`;
}

export function complexHead(raw: ComplexHeadInput): ComplexHead {
  const input = {
    ...raw,
    name: normalizeText(raw.name),
    city: normalizeText(raw.city),
    address: normalizeText(raw.address ?? ''),
    province: normalizeText(raw.province ?? ''),
    sports: raw.sports.map(normalizeText).filter((sport) => sport !== ''),
    services: raw.services.map(normalizeText).filter((service) => service !== ''),
  };
  const ownImage = raw.ownImage || null;
  const generated = ownImage === null;
  const sports = input.sports.slice(0, MAX_DESCRIPTION_SPORTS).map((sport) => sport.toLowerCase());
  // Only facts that hold for months: what is played, the place and its
  // services. No booking channel (online or WhatsApp flips when payments are
  // connected) and no court count: a search snippet lags the page by weeks,
  // so a volatile fact there reads as wrong (owner rule).
  const subject = sports.length > 0 ? `Canchas de ${joinSpanish(sports)} en ` : 'Canchas en ';
  const where = [input.name, input.address, input.city].filter((part) => part !== '').join(', ');
  const services = input.services.slice(0, MAX_DESCRIPTION_SERVICES);
  const detail = services.length > 0 ? `${services.join(', ')}.` : 'Horarios y ubicación.';

  // The services are the first thing dropped when the sentence is too long for the limit
  // or for the search snippet's width.
  const place = `${subject}${where}.`;
  const withDetail = `${place} ${detail}`;
  const description = fitsSnippet(withDetail, DESCRIPTION_MAX) ? withDetail : cutToSnippet(place, DESCRIPTION_MAX);

  return {
    title: complexTitle(input.name, input.city, sports),
    description,
    canonical: complexCanonical(input.slug),
    image:
      ownImage ??
      shareImageUrl(input.slug, {
        name: input.name,
        city: input.city,
        province: input.province,
        sports: input.sports,
      }),
    imageWidth: generated ? SHARE_IMAGE_WIDTH : null,
    imageHeight: generated ? SHARE_IMAGE_HEIGHT : null,
    imageAlt: generated ? shareImageAlt(input.name, input.city, input.sports) : null,
    locale: 'es_AR',
  };
}

/** The headline of a deleted complex's page. It is the H1, and the title when it fits. */
export function goneHeadline(name: string): string {
  return `${normalizeText(name)} ya no toma reservas por Vibe`;
}

/**
 * The <title> of a deleted complex's page: the headline, or without " por Vibe" when that
 * is over TITLE_MAX characters, the same length rule the SEO gate applies to titles.
 */
export function goneTitle(name: string): string {
  const headline = goneHeadline(name);
  return headline.length <= TITLE_MAX ? headline : `${normalizeText(name)} ya no toma reservas`;
}

/** The lead under the headline: the other courts of the city, or the other cities when there are none. */
export function goneLead(city: string, hasAlternatives: boolean): string {
  return hasAlternatives
    ? `Pero hay otras canchas en ${normalizeText(city)} donde podés reservar online.`
    : 'Mirá las canchas de otras ciudades.';
}

/** The meta description of a deleted complex's page: one sentence that points to the courts that remain. */
export function goneDescription(city: string, hasAlternatives: boolean): string {
  return hasAlternatives
    ? `Mirá otras canchas en ${normalizeText(city)} que podés reservar online en Vibe.`
    : 'Mirá las canchas de otras ciudades en Vibe.';
}
