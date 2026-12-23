/**
 * The layout of the Instagram stories: the kit's story frame (photo, tint, glow, the margins that
 * keep Instagram's bars off the words) with the free hours or the freed slot in the middle, and
 * the complex's address at the bottom. No QR: a story is seen on the phone that would scan it.
 */
import type { CSSProperties, ReactElement, ReactNode } from 'react';
import { BG, FONT_FAMILY, GREEN, MUTED, TEXT, box, glow } from '../og/render.ts';
import { STORY_LAYOUT } from '../kit/kit-image.ts';
import { GLASS, SHADOW, backdrop, brandMark, type KitArt } from '../kit/kit-tree.ts';
import type { SportHours, StoryText } from './story-text.ts';

export const STORY_WIDTH = 1080;
export const STORY_HEIGHT = 1920;

const LAYOUT = STORY_LAYOUT;

/**
 * Darkens the top of the photo behind the name and the headline: a story's photo can put a
 * floodlight right there (the football one does), and the green headline vanishes on it.
 */
const TITLE_SHADE =
  'linear-gradient(180deg, rgba(11,11,11,0.75) 0%, rgba(11,11,11,0.6) 22%, rgba(11,11,11,0) 38%)';
const CENTERED: CSSProperties = { flexDirection: 'column', alignItems: 'center' };

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/**
 * With two or three sports the card alone takes most of the frame, so the name, the chips and the
 * spacing shrink. Otherwise a long name pushes the address and the logo under Instagram's bar.
 */
function isCompact(text: StoryText): boolean {
  return text.sections.length > 1;
}

function titleBlock(text: StoryText): ReactElement {
  return box(
    { ...CENTERED, width: '100%', gap: 24 },
    box(
      {
        display: '-webkit-box',
        width: '100%',
        fontSize: isCompact(text) ? 72 : LAYOUT.nameSize,
        fontWeight: 700,
        lineHeight: 1.05,
        letterSpacing: -2,
        textAlign: 'center',
        overflow: 'hidden',
        WebkitLineClamp: 2,
        WebkitBoxOrient: 'vertical',
        textOverflow: 'ellipsis',
        textShadow: SHADOW,
      },
      text.name,
    ),
    box(
      { ...CENTERED, gap: 8 },
      box(
        { fontSize: 72, fontWeight: 700, color: GREEN, textAlign: 'center', letterSpacing: -1, textShadow: SHADOW },
        text.headline,
      ),
      ...(text.dateLine ? [box({ fontSize: 48, fontWeight: 700, textShadow: SHADOW }, text.dateLine)] : []),
    ),
  );
}

/** One free hour as a pill. */
function hourChip(hour: string, compact: boolean): ReactElement {
  return box(
    {
      padding: compact ? '8px 26px' : '14px 30px',
      borderRadius: 999,
      backgroundColor: 'rgba(255,255,255,0.1)',
      border: `2px solid rgba(29,185,84,0.7)`,
      fontSize: compact ? 46 : 52,
      fontWeight: 700,
    },
    hour,
  );
}

function sportBlock(section: SportHours, compact: boolean): ReactElement {
  const more =
    section.more > 0
      ? [box({ fontSize: 38, color: MUTED }, section.more === 1 ? 'y 1 horario más' : `y ${section.more} horarios más`)]
      : [];
  const sport = box({ fontSize: 44, fontWeight: 700, color: compact ? TEXT : MUTED }, section.sport);
  return box(
    { ...CENTERED, gap: compact ? 16 : 24, width: '100%' },
    // Compact: the count goes beside the sport, which saves a row per sport.
    ...(compact ? [box({ alignItems: 'baseline', gap: 18 }, sport, ...more)] : [sport]),
    box(
      { flexWrap: 'wrap', justifyContent: 'center', gap: compact ? 16 : 20, width: '100%' },
      ...section.hours.map((hour) => hourChip(hour, compact)),
    ),
    ...(compact ? [] : more),
  );
}

function freeCard(text: StoryText): ReactElement {
  if (text.empty) {
    return box(
      { ...GLASS, ...CENTERED, width: '100%', padding: '72px 40px' },
      box({ fontSize: 56, fontWeight: 700, textAlign: 'center' }, text.empty),
    );
  }
  return box(
    { ...GLASS, ...CENTERED, gap: isCompact(text) ? 32 : 48, width: '100%', padding: isCompact(text) ? '32px 32px' : '48px 40px' },
    ...text.sections.map((section) => sportBlock(section, isCompact(text))),
  );
}

function freedCard(text: StoryText): ReactElement {
  const slot = text.slot;
  if (!slot) return box({});
  return box(
    { ...GLASS, ...CENTERED, gap: 16, width: '100%', padding: '56px 40px' },
    box({ fontSize: 52, color: MUTED }, capitalize(slot.day)),
    box({ fontSize: 220, fontWeight: 700, lineHeight: 1, letterSpacing: -6, color: TEXT }, slot.time),
    box(
      {
        display: '-webkit-box',
        maxWidth: '100%',
        fontSize: 52,
        fontWeight: 700,
        textAlign: 'center',
        overflow: 'hidden',
        WebkitLineClamp: 2,
        WebkitBoxOrient: 'vertical',
        textOverflow: 'ellipsis',
      },
      slot.sport ? `${slot.court} - ${slot.sport}` : slot.court,
    ),
  );
}

/** The address shrinks with its length, down to a size still read on a phone; past it, it wraps. */
function linkSize(link: string): number {
  return Math.max(36, Math.min(52, Math.floor((STORY_WIDTH - 2 * LAYOUT.side) / (link.length * 0.54))));
}

/** The address: the only way in a story offers, typed or tapped from the profile. */
function addressBlock(text: StoryText): ReactElement {
  return box(
    { ...CENTERED, gap: 12 },
    box({ fontSize: 44, color: MUTED, textShadow: SHADOW }, 'Reservá en'),
    box({ fontSize: linkSize(text.link), fontWeight: 700, textAlign: 'center', textShadow: SHADOW }, text.link),
  );
}

export function storyTree(text: StoryText, art: KitArt): ReactElement {
  const middle = text.slot ? freedCard(text) : freeCard(text);
  // The logo keeps its size; the column shrinks the card instead.
  const blocks: ReactNode[] = [titleBlock(text), middle, addressBlock(text), box({ flexShrink: 0 }, brandMark(art.logo))];
  return box(
    {
      position: 'relative',
      width: STORY_WIDTH,
      height: STORY_HEIGHT,
      flexDirection: 'column',
      overflow: 'hidden',
      backgroundColor: BG,
      color: TEXT,
      fontFamily: FONT_FAMILY,
    },
    ...backdrop(art.photo, LAYOUT),
    box({ position: 'absolute', top: 0, left: 0, width: STORY_WIDTH, height: STORY_HEIGHT, backgroundImage: TITLE_SHADE }),
    glow({ top: -200, right: -260 }, 900),
    box(
      {
        position: 'absolute',
        top: LAYOUT.top,
        right: LAYOUT.side,
        bottom: LAYOUT.bottom,
        left: LAYOUT.side,
        ...CENTERED,
        justifyContent: 'space-between',
        gap: LAYOUT.gap,
      },
      ...blocks,
    ),
  );
}
