import { describe, expect, it } from 'vitest';
import { instagramDailyStoryUrl, landingTutorialUrl, publicComplexUrl } from './publicPaths';

describe('publicComplexUrl', () => {
  it('points a complex storefront at the landing, under the /c/ prefix', () => {
    expect(publicComplexUrl('los-alamos')).toBe('https://vibe.com.ar/c/los-alamos');
  });
});

describe('landingTutorialUrl', () => {
  it('points a tutorial at the landing, under /tutoriales/', () => {
    expect(landingTutorialUrl('plazo-de-acreditacion-mercado-pago')).toBe(
      'https://vibe.com.ar/tutoriales/plazo-de-acreditacion-mercado-pago',
    );
  });
});

describe('instagramDailyStoryUrl', () => {
  it("points at the landing's daily story preview for the complex, drawn even with nothing free", () => {
    expect(instagramDailyStoryUrl('los-alamos')).toBe('https://vibe.com.ar/historias/c/los-alamos/libres.jpg?vista=1');
  });
});
