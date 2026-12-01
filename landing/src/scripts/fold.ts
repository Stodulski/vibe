/**
 * Accent- and case-insensitive text for the city search. The page's view model builds
 * each city's search key with it and the browser folds what the visitor types the same
 * way, so "Córdoba", "cordoba" and "CORDOBA" all match. Pure, no DOM.
 */
export function foldSearch(text: string): string {
  return text
    .normalize('NFD')
    .replace(/\p{M}+/gu, '')
    .toLowerCase()
    .replace(/\s+/g, ' ')
    .trim();
}
