import { DetailSheetHeader } from '@/shared/components/common/DetailSheetHeader';
import { LoadingButton } from '@/shared/components/common/LoadingButton';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { ES_AR } from '@/shared/i18n/es_AR';

const t = ES_AR;

export function ClientDetailLoadError({ onRetry, retrying }: { onRetry: () => void; retrying: boolean }) {
  return (
    <div role="alert" className="flex flex-col items-center gap-2 py-4 text-center">
      <p className="text-text-tertiary text-sm">{t.common.loadError}</p>
      <LoadingButton variant="outline" size="sm" loading={retrying} onClick={onRetry}>
        {t.layout.retry}
      </LoadingButton>
    </div>
  );
}

export function ClientDetailRowsSkeleton() {
  return (
    <div className="space-y-2" role="status" aria-label={t.common.loading}>
      {[0, 1, 2].map((i) => (
        <Skeleton key={i} className="h-8 w-full rounded-lg" />
      ))}
    </div>
  );
}

/** The drawer while only the client's name is known (a "Top clientes" row). */
export function ClientDetailPreview({
  name,
  isError,
  retrying,
  onRetry,
}: {
  name: string;
  isError: boolean;
  retrying: boolean;
  onRetry: () => void;
}) {
  return (
    <>
      <DetailSheetHeader title={name} />
      <div className="px-6 pt-2">
        {isError ? <ClientDetailLoadError onRetry={onRetry} retrying={retrying} /> : <ClientDetailRowsSkeleton />}
      </div>
    </>
  );
}
