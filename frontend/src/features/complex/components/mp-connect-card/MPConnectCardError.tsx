import { AlertCircle } from 'lucide-react';
import { Button } from '@/shared/components/ui/button';
import { ES_AR } from '@/shared/i18n/es_AR';

const t = ES_AR;

export function MPConnectCardError({ onRetry }: { onRetry: () => void }) {
  return (
    <div role="alert" className="flex flex-col items-center justify-center gap-3 py-8">
      <AlertCircle className="text-text-tertiary size-8" />
      <p className="text-text-tertiary text-sm">{t.common.error}</p>
      <Button variant="outline" size="sm" onClick={onRetry}>
        {t.common.refresh}
      </Button>
    </div>
  );
}
