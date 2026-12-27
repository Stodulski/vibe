/* Width of a title or description as Google draws it in the results page: Arial,
   20px for the title and 14px for the description. Google cuts the title around
   600px and the description around 920px.

   The widths are Arial's advance widths at 100px, measured once in Chromium with a
   canvas (Liberation Sans, metric-compatible). Summing them per character stays within
   3px of the canvas measure for every guide and tutorial description, and needs no
   browser or font at run time. A character not in the table counts as a digit. The SEO
   gate (scripts/seo-gate.mjs) checks every page with it, and the generated descriptions
   are cut with it (cutToSnippet in copy.ts). */
const WIDTH_AT_100PX: Record<string, number> = {
  "0": 55.62, "1": 55.62, "2": 55.62, "3": 55.62, "4": 55.62, "5": 55.62, "6": 55.62, "7": 55.62,
  "8": 55.62, "9": 55.62, " ": 27.78, "!": 27.78, "\"": 35.5, "#": 55.62, "$": 55.62, "%": 88.92,
  "&": 66.7, "'": 19.09, "(": 33.3, ")": 33.3, "*": 38.92, "+": 58.4, ",": 27.78, "-": 33.3,
  ".": 27.78, "/": 27.78, ":": 27.78, ";": 27.78, "<": 58.4, "=": 58.4, ">": 58.4, "?": 55.62,
  "@": 101.51, "A": 66.7, "B": 66.7, "C": 72.22, "D": 72.22, "E": 66.7, "F": 61.08, "G": 77.78,
  "H": 72.22, "I": 27.78, "J": 50, "K": 66.7, "L": 55.62, "M": 83.3, "N": 72.22, "O": 77.78,
  "P": 66.7, "Q": 77.78, "R": 72.22, "S": 66.7, "T": 61.08, "U": 72.22, "V": 66.7, "W": 94.38,
  "X": 66.7, "Y": 66.7, "Z": 61.08, "[": 27.78, "\\": 27.78, "]": 27.78, "^": 46.92, "_": 55.62,
  "`": 33.3, "a": 55.62, "b": 55.62, "c": 50, "d": 55.62, "e": 55.62, "f": 27.78, "g": 55.62,
  "h": 55.62, "i": 22.22, "j": 22.22, "k": 50, "l": 22.22, "m": 83.3, "n": 55.62, "o": 55.62,
  "p": 55.62, "q": 55.62, "r": 33.3, "s": 50, "t": 27.78, "u": 55.62, "v": 50, "w": 72.22, "x": 50,
  "y": 50, "z": 50, "{": 33.4, "|": 25.98, "}": 33.4, "~": 58.4, "á": 55.62, "é": 55.62, "í": 27.78,
  "ó": 55.62, "ú": 55.62, "Á": 66.7, "É": 66.7, "Í": 27.78, "Ó": 77.78, "Ú": 72.22, "ñ": 55.62,
  "Ñ": 72.22, "ü": 55.62, "Ü": 72.22, "¿": 61.08, "¡": 33.3, "°": 39.99, "º": 36.52, "ª": 37.01,
  "·": 33.3, "–": 55.62, "—": 100, "‘": 22.22, "’": 22.22, "“": 33.3, "”": 33.3, "…": 100,
  "€": 55.62
};
const FALLBACK = WIDTH_AT_100PX['0'];

export const SERP = {
  title: { px: 20, max: 600 },
  description: { px: 14, max: 920 },
};

/** Width in pixels of `text` drawn in Arial at `px`. */
export function serpWidth(text: string, px: number): number {
  let total = 0;
  for (const c of text) total += WIDTH_AT_100PX[c] ?? FALLBACK;
  return Math.round((total * px) / 100);
}
