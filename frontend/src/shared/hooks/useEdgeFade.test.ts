import { describe, expect, it } from 'vitest';
import { edgeFadeFor } from './useEdgeFade';

describe('edgeFadeFor', () => {
  it('fades nothing when everything fits', () => {
    expect(edgeFadeFor(0, 300, 300)).toBe('none');
  });
  it('fades only the end at the start of a longer row', () => {
    expect(edgeFadeFor(0, 900, 300)).toBe('end');
  });
  it('fades both edges in the middle', () => {
    expect(edgeFadeFor(250, 900, 300)).toBe('both');
  });
  it('fades only the start once scrolled to the end, sub-pixel leftovers included', () => {
    expect(edgeFadeFor(599, 900, 300)).toBe('start');
  });
});
