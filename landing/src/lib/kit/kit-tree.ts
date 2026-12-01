/**
 * The pieces the Instagram stories share: the photo backdrop with its tint, the glass and the
 * shadow that keep words readable on it, and the Vibe logo.
 */
import { createElement, type CSSProperties, type ReactElement, type ReactNode } from 'react';
import { box } from '../og/render.ts';
import type { KitLayout } from './kit-image.ts';

/** Lifts the words off the photo. */
export const SHADOW = '0 4px 24px rgba(0,0,0,0.6)';

/** The glass the steps sit on: light enough to read the photo through, dark enough for the words. */
export const GLASS: CSSProperties = {
  backgroundColor: 'rgba(11,11,11,0.55)',
  border: '2px solid rgba(255,255,255,0.12)',
  borderRadius: 32,
};

/**
 * The tint over the photo: black from the bottom, where most words sit, and green from the top
 * corner, the brand's light. The photo stays visible in the middle band.
 */
const OVERLAY_DARK =
  'linear-gradient(180deg, rgba(11,11,11,0.3) 0%, rgba(11,11,11,0.1) 35%, rgba(11,11,11,0.55) 70%, rgba(11,11,11,0.8) 100%)';
const OVERLAY_GREEN = 'linear-gradient(150deg, rgba(29,185,84,0.4) 0%, rgba(29,185,84,0.08) 40%, rgba(29,185,84,0) 60%)';

/** The width the Vibe logo is drawn at; its height follows the logo's own proportions. */
const LOGO_WIDTH = 220;
/** logo.svg's viewBox is 975.07 x 683.53. */
const LOGO_HEIGHT = Math.round((LOGO_WIDTH * 683.53) / 975.07);

/** The Vibe logo, the same mark the landing shows. */
export function brandMark(logo: string): ReactElement {
  return createElement('img', {
    src: logo,
    width: LOGO_WIDTH,
    height: LOGO_HEIGHT,
    style: { width: LOGO_WIDTH, height: LOGO_HEIGHT },
  });
}

/** The photo filling the picture, cropped from its center, under the black and green tint. */
export function backdrop(photo: string, layout: KitLayout): ReactNode[] {
  const fill: CSSProperties = { position: 'absolute', top: 0, left: 0, width: layout.width, height: layout.height };
  return [
    createElement('img', {
      src: photo,
      width: layout.width,
      height: layout.height,
      style: { ...fill, objectFit: 'cover' },
    }),
    box({ ...fill, backgroundImage: OVERLAY_DARK }),
    box({ ...fill, backgroundImage: OVERLAY_GREEN }),
  ];
}

/** The pictures a story draws, as data URLs: the backdrop photo and the Vibe logo. */
export interface KitArt {
  photo: string;
  logo: string;
}
