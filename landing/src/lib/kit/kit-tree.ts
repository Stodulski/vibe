/**
 * The pieces the Instagram stories share: the photo backdrop with the shade that keeps words
 * readable on it, and the Vibe logo.
 */
import { createElement, type CSSProperties, type ReactElement, type ReactNode } from 'react';
import { box } from '../og/render.ts';
import type { KitLayout } from './kit-image.ts';

/** Lifts the words off the photo. */
export const SHADOW = '0 4px 24px rgba(0,0,0,0.6)';

/**
 * The shade over the photo: dark behind the headline and behind the hours, and light in the band
 * between them, where the court shows. Strong enough at the top for a daylight sky.
 */
const SHADE =
  'linear-gradient(180deg, rgba(11,11,11,0.78) 0%, rgba(11,11,11,0.66) 30%, rgba(11,11,11,0.12) 44%, rgba(11,11,11,0.82) 62%, rgba(11,11,11,0.94) 100%)';

/** The same for a story whose hours start halfway up: the light band is short and stays darker. */
const DENSE_SHADE =
  'linear-gradient(180deg, rgba(11,11,11,0.78) 0%, rgba(11,11,11,0.66) 30%, rgba(11,11,11,0.5) 40%, rgba(11,11,11,0.74) 48%, rgba(11,11,11,0.94) 100%)';

/** The width the Vibe logo is drawn at; its height follows the logo's own proportions. */
const LOGO_WIDTH = 96;
/** logo.svg's viewBox is 975.07 x 683.53. */
const LOGO_HEIGHT = Math.round((LOGO_WIDTH * 683.53) / 975.07);

/** The Vibe logo, the same mark the landing shows. */
export function brandMark(logo: string): ReactElement {
  return createElement('img', {
    src: logo,
    width: LOGO_WIDTH,
    height: LOGO_HEIGHT,
    style: { width: LOGO_WIDTH, height: LOGO_HEIGHT, flexShrink: 0 },
  });
}

/** The photo filling the picture, cropped from its center, under the shade. */
export function backdrop(photo: string, layout: KitLayout, dense: boolean): ReactNode[] {
  const fill: CSSProperties = { position: 'absolute', top: 0, left: 0, width: layout.width, height: layout.height };
  return [
    createElement('img', {
      src: photo,
      width: layout.width,
      height: layout.height,
      style: { ...fill, objectFit: 'cover' },
    }),
    box({ ...fill, backgroundImage: dense ? DENSE_SHADE : SHADE }),
  ];
}

/** The pictures a story draws, as data URLs: the backdrop photo and the Vibe logo. */
export interface KitArt {
  photo: string;
  logo: string;
}
