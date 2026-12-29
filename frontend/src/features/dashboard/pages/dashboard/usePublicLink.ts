import { useCallback, useEffect, useRef, useState } from 'react';
import { toast } from 'sonner';
import { ES_AR } from '@/shared/i18n/es_AR';

const t = ES_AR;

const sharedKey = (complexId: string) => `vibe.publicLinkShared.${complexId}`;

/** Remembered per browser. Storage can be blocked (private mode, policy), and then it just reads as not shared. */
function readShared(complexId: string): boolean {
  try {
    return window.localStorage.getItem(sharedKey(complexId)) === '1';
  } catch {
    return false;
  }
}

function writeShared(complexId: string) {
  try {
    window.localStorage.setItem(sharedKey(complexId), '1');
  } catch {
    // Not remembered; the checklist will offer sharing again.
  }
}

function isAbort(error: unknown): boolean {
  return error instanceof Error && error.name === 'AbortError';
}

/**
 * Copying and sharing the complex's public booking link, and whether the
 * owner has done either from this browser (the checklist's "Compartí tu link"
 * step). Sharing opens the phone's share sheet where there is one, and
 * WhatsApp with the link in the message everywhere else, because that is
 * where clubs talk to their players.
 */
export function usePublicLink(complexId: string, complexName: string, publicUrl: string) {
  const [, setVersion] = useState(0);
  const [copied, setCopied] = useState(false);
  const copiedTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(
    () => () => {
      if (copiedTimeoutRef.current) clearTimeout(copiedTimeoutRef.current);
    },
    [],
  );

  const markShared = useCallback(() => {
    writeShared(complexId);
    setVersion((v) => v + 1);
  }, [complexId]);

  const copy = useCallback(async () => {
    try {
      await navigator.clipboard.writeText(publicUrl);
    } catch {
      toast.error(t.dashboard.linkCopyError);
      return;
    }
    toast.success(t.dashboard.linkCopied);
    markShared();
    setCopied(true);
    if (copiedTimeoutRef.current) clearTimeout(copiedTimeoutRef.current);
    copiedTimeoutRef.current = setTimeout(() => {
      setCopied(false);
    }, 2000);
  }, [publicUrl, markShared]);

  const share = useCallback(async () => {
    const text = t.dashboard.shareLinkText(complexName);
    if (typeof navigator.share === 'function') {
      try {
        await navigator.share({ title: complexName, text, url: publicUrl });
        markShared();
      } catch (error) {
        // Closing the sheet without picking anyone is not sharing.
        if (!isAbort(error)) toast.error(t.dashboard.linkShareError);
      }
      return;
    }
    window.open(`https://wa.me/?text=${encodeURIComponent(`${text} ${publicUrl}`)}`, '_blank', 'noopener,noreferrer');
    markShared();
  }, [complexName, publicUrl, markShared]);

  return { shared: readShared(complexId), copied, copy, share };
}
