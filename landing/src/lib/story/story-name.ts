/**
 * The complex's name as a generated image draws it, a story or the share card. The renderer has only the bundled Geist files and no
 * fallback font, so a character they lack is published as a crossed box.
 */

/** The characters all three bundled weights have a glyph for, read from their cmap tables. */
const DRAWABLE =
  /^[\x20-\x7e\xa0-\xac\xae-\xff\u0102\u0131\u0152\u0153\u02bc\u02c6\u02da\u02dc\u0300\u0301\u0303\u0304\u0308\u0309\u0323\u2013\u2014\u2018-\u201a\u201c-\u201e\u2022\u2026\u2032\u2033\u2039\u203a\u2044\u20ac\u2122\u2191\u2193\u2212]$/;

/** Stands where something visible was removed, until its neighbours are tidied. */
const GAP = '\0';
const SEPARATOR = String.raw`[-–—·•|/&+,:;]`;
/** What a removal can leave with nothing to separate, and what replaces it. */
const DANGLING: ReadonlyArray<readonly [RegExp, string]> = [
  [new RegExp(String.raw`[([{]${GAP}[)\]}]`, 'g'), GAP],
  [new RegExp(`(${SEPARATOR})${GAP}${SEPARATOR}`, 'g'), `$1${GAP}`],
  [new RegExp(`^${GAP}${SEPARATOR}`), GAP],
  [new RegExp(`${SEPARATOR}${GAP}$`), GAP],
  [new RegExp(String.raw`([([{¡¿])${GAP}`, 'g'), '$1'],
  [new RegExp(String.raw`${GAP}(?=[)\]}!?.,;:]|$)|^${GAP}`, 'g'), ''],
];

/** One character as Geist can draw it: itself, its plain form ("Š" as "S"), or a gap. */
function drawableChar(char: string): string {
  if (DRAWABLE.test(char)) return char;
  // The other hyphens have no glyph either.
  if (/[\u2010-\u2012]/.test(char)) return '-';
  const plain = [...char.normalize('NFKD')].filter((part) => !/\p{M}/u.test(part));
  return plain.length > 0 && plain.every((part) => DRAWABLE.test(part)) ? plain.join('') : GAP;
}

/** The text with only what Geist draws, which can be nothing. */
export function drawableText(raw: string): string {
  const visible = raw
    .normalize('NFC')
    // Invisible: joiners, variation selectors, tags, skin tones and the keycap frame. A keycapped
    // "#" or "*" is an emoji as a whole; a keycapped digit is still its number.
    .replace(/[#*]\ufe0f?\u20e3/g, GAP)
    .replace(/[\p{Cf}\u{fe00}-\u{fe0f}\u{1f3fb}-\u{1f3ff}\u20e3]/gu, '')
    .replace(/\s+/g, ' ');
  let text = [...visible].map((char) => (char === GAP ? GAP : drawableChar(char))).join('');
  for (let previous = ''; previous !== text; ) {
    previous = text;
    text = text.replace(/[ \0]*\0[ \0]*/g, GAP);
    for (const [pattern, replacement] of DANGLING) text = text.replace(pattern, replacement);
  }
  return text.replaceAll(GAP, ' ').replace(/ +/g, ' ').trim();
}

/** The name with only what Geist draws; the slug's words when nothing readable is left. */
export function drawableName(name: string, slug: string): string {
  const cleaned = drawableText(name);
  if (/[\p{L}\p{N}]/u.test(cleaned)) return cleaned;
  const words = slug.split('-').filter(Boolean).join(' ');
  return words.charAt(0).toUpperCase() + words.slice(1);
}
