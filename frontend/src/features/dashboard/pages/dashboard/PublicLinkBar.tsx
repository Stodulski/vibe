import { Copy, Check, Share2 } from 'lucide-react';
import { ES_AR } from '@/shared/i18n/es_AR';
import { PUBLIC_LINK_BAR_CLASS } from '../../components/dashboardLayout';

const t = ES_AR;

const BUTTON_CLASS =
  'border-border-subtle bg-bg-base hover:bg-bg-overlay inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full border px-2.5 text-sm font-medium transition-colors';

interface PublicLinkBarProps {
  publicUrl: string;
  copied: boolean;
  onCopy: () => void;
  onShare: () => void;
}

export function PublicLinkBar({ publicUrl, copied, onCopy, onShare }: PublicLinkBarProps) {
  // The protocol is chrome, not information — dropping it from what's shown
  // (the copy button still puts the real, complete URL on the clipboard)
  // frees up room for the part that's actually distinguishing: the slug.
  const displayUrl = publicUrl.replace(/^https?:\/\//, '');

  return (
    <div className={PUBLIC_LINK_BAR_CLASS}>
      <span className="text-primary-400 min-w-0 truncate text-sm" title={publicUrl}>
        {displayUrl}
      </span>
      {/* Sized to the line of text it sits next to; touch devices still get
          the 44px target from the global pointer:coarse rule. */}
      <button type="button" onClick={onCopy} className={`${BUTTON_CLASS} text-primary-400`}>
        {copied ? <Check className="text-success-text size-3.5" /> : <Copy className="text-primary-400 size-3.5" />}
        <span className="hidden sm:inline">{t.dashboard.copyLink}</span>
        <span className="sr-only sm:hidden">{t.dashboard.copyLink}</span>
      </button>
      {/* Labelled on every width: sharing is the step the checklist asks
          for, so it should not hide behind an icon on a phone. */}
      <button type="button" onClick={onShare} className={`${BUTTON_CLASS} text-primary-400`}>
        <Share2 className="size-3.5" />
        {t.dashboard.shareLink}
      </button>
    </div>
  );
}
