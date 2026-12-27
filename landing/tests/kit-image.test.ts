/**
 * The story layout: its size and the space it keeps free of key text. Run with `pnpm test:unit`.
 */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { STORY_LAYOUT } from '../src/lib/kit/kit-image.ts';

test('a story is 1080x1920', () => {
  assert.deepEqual([STORY_LAYOUT.width, STORY_LAYOUT.height], [1080, 1920]);
});

test('a story keeps at least its top 220px and bottom 260px free of key text, and a 64px side margin', () => {
  assert.ok(STORY_LAYOUT.top >= 220);
  assert.equal(STORY_LAYOUT.bottom, 260);
  assert.equal(STORY_LAYOUT.side, 64);
});
