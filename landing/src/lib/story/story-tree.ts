/**
 * The layout of the Instagram stories, read like a poster: the complex and the headline at the
 * top, the court's photo in the middle, and the free hours or the freed slot at the bottom, over the
 * complex's address. Instagram's bars cover none of the words. No QR: a story is seen on the phone
 * that would scan it.
 */
import type { CSSProperties, ReactElement } from 'react';
import { BG, FONT_FAMILY, GREEN, TEXT, box } from '../og/render.ts';
import { STORY_LAYOUT } from '../kit/kit-image.ts';
import { SHADOW, backdrop, brandMark, type KitArt } from '../kit/kit-tree.ts';
import { HOURS_PER_ROW, type HourRow, type SportHours, type StoryText } from './story-text.ts';

export const STORY_WIDTH = 1080;
export const STORY_HEIGHT = 1920;

const LAYOUT = STORY_LAYOUT;
const CONTENT_WIDTH = STORY_WIDTH - 2 * LAYOUT.side;
/** The secondary text: lighter than the cards' MUTED, since it sits on a photo. */
const SOFT = '#d6d6d6';
/** Where the logo starts: inside the top margin, as low as it goes without touching the name. */
const LOGO_TOP = 128;
const CHIP_GAP = 16;
const CHIP_WIDTH = Math.floor((CONTENT_WIDTH - CHIP_GAP * (HOURS_PER_ROW - 1)) / HOURS_PER_ROW);
const COLUMN: CSSProperties = { flexDirection: 'column', width: '100%' };

/** A character's width in ems, from the heaviest Geist file's own widths, grouped and rounded up. */
function charWidth(char: string): number {
  if (/[mwMW]/.test(char)) return 0.94;
  if (/[iljíI .,:;']/.test(char)) return 0.34;
  if (/[frt1/()-]/.test(char)) return 0.5;
  return /[\p{Lu}0&]/u.test(char) ? 0.75 : 0.66;
}

/** The largest size, from `min` up to `max`, at which bold text fits `width` on one line. */
function fitSize(text: string, width: number, min: number, max: number): number {
  const ems = [...text].reduce((total, char) => total + charWidth(char), 0);
  return Math.max(min, Math.min(max, Math.floor(width / Math.max(1, ems))));
}

/** At most `lines` lines, then an ellipsis. */
function clamp(lines: number): CSSProperties {
  return {
    display: '-webkit-box',
    maxWidth: '100%',
    overflow: 'hidden',
    WebkitLineClamp: lines,
    WebkitBoxOrient: 'vertical',
    textOverflow: 'ellipsis',
  };
}

function titleBlock(text: StoryText): ReactElement {
  const title = [text.headline, text.accent].filter(Boolean).join(' ');
  const size = fitSize(title, CONTENT_WIDTH, 80, 136);
  const words: CSSProperties = { fontSize: size, fontWeight: 900, lineHeight: 1, letterSpacing: -3, textShadow: SHADOW };
  return box(
    { ...COLUMN, gap: 28, flexShrink: 0 },
    box(
      {
        ...clamp(1),
        fontSize: fitSize(text.name, CONTENT_WIDTH, 34, LAYOUT.nameSize),
        fontWeight: 700,
        lineHeight: 1.2,
        textShadow: SHADOW,
      },
      text.name,
    ),
    // One line across the whole width, so every title is as large as its words allow.
    box(
      { width: '100%', gap: Math.round(size * 0.24), whiteSpace: 'nowrap' },
      box(words, text.headline),
      ...(text.accent ? [box({ ...words, color: GREEN }, text.accent)] : []),
    ),
    ...(text.dateLine ? [box({ fontSize: 54, fontWeight: 700, textShadow: SHADOW }, text.dateLine)] : []),
  );
}

/** One free hour. Every chip has the same width, so the hours line up in columns. */
function hourChip(hour: string): ReactElement {
  return box(
    {
      width: CHIP_WIDTH,
      height: 92,
      alignItems: 'center',
      justifyContent: 'center',
      borderRadius: 20,
      backgroundColor: TEXT,
      color: BG,
      fontSize: 56,
      fontWeight: 700,
      letterSpacing: -1,
    },
    hour,
  );
}

function hourRow(row: HourRow): ReactElement {
  return box(
    { ...COLUMN, gap: 12 },
    ...(row.label ? [box({ fontSize: 40, fontWeight: 700, color: SOFT, textShadow: SHADOW }, row.label)] : []),
    box({ flexWrap: 'wrap', gap: CHIP_GAP, width: '100%' }, ...row.hours.map(hourChip)),
  );
}

function sportBlock(section: SportHours): ReactElement {
  const more = section.more === 1 ? '+1 horario' : `+${section.more} horarios`;
  return box(
    { ...COLUMN, gap: 20 },
    box(
      { width: '100%', alignItems: 'baseline', justifyContent: 'space-between' },
      box({ fontSize: 52, fontWeight: 700, textShadow: SHADOW }, section.sport),
      ...(section.more > 0 ? [box({ fontSize: 40, fontWeight: 700, color: SOFT, textShadow: SHADOW }, more)] : []),
    ),
    ...section.rows.map(hourRow),
  );
}

function freeBlock(text: StoryText): ReactElement {
  if (text.empty) return box({ fontSize: fitSize(text.empty, CONTENT_WIDTH, 48, 72), fontWeight: 700, lineHeight: 1.1 }, text.empty);
  return box({ ...COLUMN, gap: 36 }, ...text.sections.map(sportBlock));
}

function freedBlock(slot: NonNullable<StoryText['slot']>): ReactElement {
  return box(
    { ...COLUMN, gap: 12 },
    box({ fontSize: 60, fontWeight: 700, textShadow: SHADOW }, slot.day.charAt(0).toUpperCase() + slot.day.slice(1)),
    box({ fontSize: 320, fontWeight: 900, lineHeight: 0.95, letterSpacing: -16 }, slot.time),
    box(
      { ...clamp(2), fontSize: 60, fontWeight: 700, lineHeight: 1.15 },
      slot.sport ? `${slot.court} - ${slot.sport}` : slot.court,
    ),
  );
}

/** The address, the only way in a story offers. A long one shrinks, then wraps. */
function footer(text: StoryText): ReactElement {
  return box(
    { ...COLUMN, gap: 6, flexShrink: 0 },
    box({ fontSize: 40, fontWeight: 700, color: SOFT, textShadow: SHADOW }, 'Reservá en'),
    box(
      {
        fontSize: fitSize(text.link, CONTENT_WIDTH, 26, 60),
        fontWeight: 700,
        lineHeight: 1.15,
        wordBreak: 'break-word',
      },
      text.link,
    ),
  );
}

/** Lines of hours in the story: past three they reach the middle of the photo, which is then darkened. */
function chipRows(text: StoryText): number {
  const blocks = text.sections.flatMap((section) => section.rows);
  return blocks.reduce((total, block) => total + Math.ceil(block.hours.length / HOURS_PER_ROW), 0);
}

export function storyTree(text: StoryText, art: KitArt): ReactElement {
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
    ...backdrop(art.photo, LAYOUT, chipRows(text) > 3),
    box(
      {
        position: 'absolute',
        top: LAYOUT.top,
        left: LAYOUT.side,
        width: CONTENT_WIDTH,
        height: STORY_HEIGHT - LAYOUT.top - LAYOUT.bottom,
        flexDirection: 'column',
        justifyContent: 'space-between',
      },
      titleBlock(text),
      box(
        { ...COLUMN, gap: LAYOUT.gap },
        text.slot ? freedBlock(text.slot) : freeBlock(text),
        footer(text),
      ),
    ),
    // The logo takes no room from the words: it sits in the top margin, under Instagram's own bar.
    box(
      { position: 'absolute', top: LOGO_TOP, left: 0, width: STORY_WIDTH, justifyContent: 'center' },
      brandMark(art.logo),
    ),
  );
}
