/**
 * The size of an Instagram story and the space it keeps free of key text, so the platform's top
 * and reply bars cover none of it. Pure, so node:test can run it.
 */

export interface KitLayout {
  width: number;
  height: number;
  /** Clear space above the first key line: 220px for the platform's top bar, and air under the logo. */
  top: number;
  /** Clear space below the last key line. A story keeps 260px free for the reply bar. */
  bottom: number;
  /** The margin on both sides. */
  side: number;
  /** Space between the blocks. */
  gap: number;
  /** Font size of the complex name. */
  nameSize: number;
}

export const STORY_LAYOUT: Readonly<KitLayout> = {
  width: 1080,
  height: 1920,
  top: 264,
  bottom: 260,
  side: 64,
  gap: 56,
  nameSize: 60,
};
