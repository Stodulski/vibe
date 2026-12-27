import { Upload, Camera, ImageIcon } from 'lucide-react';
import { ES_AR } from '@/shared/i18n/es_AR';
import { cn } from '@/shared/lib/utils';
import type { Complex } from '@/shared/types/api.types';
import { useImageSlot } from './useImageSlot';
import { ImageDeleteConfirm } from './ImageDeleteConfirm';
import { ImageCropDialog } from './image-upload/ImageCropDialog';

const t = ES_AR;

const ACCEPTED = 'image/jpeg,image/png,image/webp';

/**
 * The exact size each kind of upload is cropped to
 * (LOGO_TARGET/COVER_TARGET), which is what a preview's intrinsic size
 * is: it tells the browser the ratio to reserve before the file loads
 * (PERF-08).
 */
const PREVIEW_SIZE = {
  logo: { width: 512, height: 512 },
  cover: { width: 1280, height: 720 },
} as const;

/**
 * The logo and the cover, arranged the way the public page arranges them.
 *
 * They were two bordered cards stacked on top of each other — one container
 * per image, for two images that are never seen apart. The cover is the banner
 * and the logo sits over its bottom-left corner, which is exactly what a
 * visitor sees, so the editor is a picture of its own result rather than a
 * pair of file pickers that happen to be adjacent.
 *
 * The images ARE the buttons. A separate "Subir logo" beside a logo slot that
 * already opens the file picker is the same action twice; the empty slot shows
 * an upload icon and the filled one shows it on hover. Deleting still needs
 * its own control, because nothing about clicking an image says "remove".
 */
export function ImageUpload({ complex }: { complex: Complex }) {
  return (
    <div className="border-border-subtle bg-bg-elevated overflow-hidden rounded-xl border">
      <div className="relative">
        <Slot
          complexId={complex.id}
          type="cover"
          url={complex.cover_url}
          label={t.complex.coverLabel}
          className="aspect-[16/9] w-full"
          rounded={false}
          empty={
            <div className="text-text-tertiary flex flex-col items-center gap-1.5">
              <ImageIcon className="size-7" />
              <span className="text-xs">{t.complex.noCover}</span>
            </div>
          }
        />
        {/* Overlapping the cover's lower edge, as on the storefront. */}
        <Slot
          complexId={complex.id}
          type="logo"
          url={complex.logo_url}
          label={t.complex.logoLabel}
          className="border-bg-elevated absolute -bottom-10 left-5 size-24 rounded-2xl border-2"
          rounded
          empty={<Camera className="text-text-tertiary size-8" />}
        />
      </div>

      <p className="text-micro text-text-tertiary px-5 pt-14 pb-5 leading-4">
        {t.complex.imageSpecs}
        <br />
        {t.complex.imageFormats}
      </p>
    </div>
  );
}

/** The uploaded image itself, deferred and sized (see PREVIEW_SIZE). */
function SlotPreview({ url, label, type }: { url: string; label: string; type: 'logo' | 'cover' }) {
  return (
    <img
      src={url}
      alt={label}
      loading="lazy"
      decoding="async"
      width={PREVIEW_SIZE[type].width}
      height={PREVIEW_SIZE[type].height}
      className="h-full w-full object-cover"
    />
  );
}

/**
 * One image: the preview, the file input behind it, and its delete control.
 *
 * The whole slot lives in one component so the file input's ref never crosses
 * a prop boundary — a ref read from a parent's object inside a child is what
 * `react-hooks/refs` exists to stop.
 */
function Slot({
  complexId,
  type,
  url,
  label,
  className,
  rounded,
  empty,
}: {
  complexId: string;
  type: 'logo' | 'cover';
  // `openapi.yaml` marks `logo_url`/`cover_url` optional as well as nullable:
  // a venue that has never uploaded one sends no key at all.
  url: string | null | undefined;
  label: string;
  className: string;
  rounded?: boolean;
  empty: React.ReactNode;
}) {
  const { fileRef, isLoading, handleFileChange, deleteMutation, pending, cancelCrop, confirmCrop } = useImageSlot(
    complexId,
    type,
  );

  return (
    <div className={cn('group/slot relative overflow-hidden', className)}>
      <input ref={fileRef} type="file" accept={ACCEPTED} className="hidden" onChange={handleFileChange} />
      <button
        type="button"
        // An empty cover shows "Sin portada", and the name has to include it.
        aria-label={!url && !isLoading && type === 'cover' ? `${label}: ${t.complex.noCover}` : label}
        onClick={() => {
          if (!isLoading) fileRef.current?.click();
        }}
        className={cn(
          'focus-self relative flex h-full w-full items-center justify-center overflow-hidden',
          'bg-bg-base transition-[filter] hover:brightness-110',
          'focus-visible:ring-primary-500 focus-visible:ring-2',
          rounded && 'rounded-2xl',
        )}
      >
        <SlotFace isLoading={isLoading} url={url} label={label} type={type} empty={empty} />
      </button>
      {pending && (
        <ImageCropDialog
          src={pending.url}
          aspect={type === 'logo' ? 1 : 16 / 9}
          small={pending.small}
          onCancel={cancelCrop}
          onConfirm={confirmCrop}
        />
      )}
      {url && (
        <SlotDelete
          label={type === 'logo' ? t.complex.deleteLogo : t.complex.deleteCover}
          disabled={isLoading}
          onConfirm={() => {
            deleteMutation.mutate({ type, currentUrl: url });
          }}
        />
      )}
    </div>
  );
}

/** The delete control, revealed on hover or focus over the slot. */
function SlotDelete({ label, disabled, onConfirm }: { label: string; disabled: boolean; onConfirm: () => void }) {
  return (
    <div className="absolute top-2 right-2 opacity-0 transition-opacity group-hover/slot:opacity-100 focus-within:opacity-100">
      <ImageDeleteConfirm label={label} disabled={disabled} onConfirm={onConfirm} />
    </div>
  );
}

/** What the slot button shows: a spinner while busy, the image, or the empty state. */
function SlotFace({
  isLoading,
  url,
  label,
  type,
  empty,
}: {
  isLoading: boolean;
  url: string | null | undefined;
  label: string;
  type: 'logo' | 'cover';
  empty: React.ReactNode;
}) {
  return (
    <>
      {isLoading ? (
        <div className="border-primary-500/30 border-t-primary-500 size-5 animate-spin rounded-full border-2" />
      ) : url ? (
        <SlotPreview url={url} label={label} type={type} />
      ) : (
        empty
      )}
      {!isLoading && url && (
        <span className="absolute inset-0 flex items-center justify-center bg-black/0 opacity-0 transition-[background-color,opacity] group-hover/slot:bg-black/40 group-hover/slot:opacity-100">
          <Upload className="size-4 text-white" />
        </span>
      )}
    </>
  );
}
