import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import { toast } from 'sonner';
import { usePublicLink } from './usePublicLink';

vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

const URL = 'https://vibe.com.ar/c/los-pinos';
const writeText = vi.fn();

function render(complexId = 'c1') {
  return renderHook(() => usePublicLink(complexId, 'Los Pinos', URL));
}

beforeEach(() => {
  window.localStorage.clear();
  writeText.mockClear();
  Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
});

afterEach(() => {
  vi.restoreAllMocks();
  Reflect.deleteProperty(navigator, 'share');
});

describe('usePublicLink', () => {
  it('opens the phone share sheet with the link when the browser has one', async () => {
    const share = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'share', { value: share, configurable: true });
    const { result } = render();

    await act(async () => {
      await result.current.share();
    });

    expect(share).toHaveBeenCalledWith(expect.objectContaining({ url: URL }));
    expect(result.current.shared).toBe(true);
  });

  it('falls back to WhatsApp with the link in the message', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null);
    const { result } = render();

    await act(async () => {
      await result.current.share();
    });

    const target = String(open.mock.calls[0]?.[0]);
    expect(target.startsWith('https://wa.me/?text=')).toBe(true);
    expect(decodeURIComponent(target)).toContain(URL);
    expect(result.current.shared).toBe(true);
  });

  // Closing the share sheet without picking anyone is not sharing.
  it('does not count a cancelled share sheet as shared', async () => {
    const abort = Object.assign(new Error('cancelled'), { name: 'AbortError' });
    Object.defineProperty(navigator, 'share', { value: vi.fn().mockRejectedValue(abort), configurable: true });
    const { result } = render();

    await act(async () => {
      await result.current.share();
    });

    expect(result.current.shared).toBe(false);
  });

  it('does not claim a copy the browser refused', async () => {
    writeText.mockRejectedValueOnce(new Error('denied'));
    const { result } = render();

    await act(async () => {
      await result.current.copy();
    });

    expect(toast.success).not.toHaveBeenCalled();
    expect(toast.error).toHaveBeenCalled();
    expect(result.current.copied).toBe(false);
    expect(result.current.shared).toBe(false);
  });

  it('counts copying the link as shared, and remembers it per complex', async () => {
    const first = render('c1');

    await act(async () => {
      await first.result.current.copy();
    });

    expect(writeText).toHaveBeenCalledWith(URL);
    expect(render('c1').result.current.shared).toBe(true);
    expect(render('c2').result.current.shared).toBe(false);
  });
});
