import { AlertCircle } from 'lucide-react';
import { ConfirmDialog } from '@/shared/components/common/ConfirmDialog';
import { Button } from '@/shared/components/ui/button';
import { ES_AR } from '@/shared/i18n/es_AR';
import { landingTutorialUrl } from '@/shared/lib/publicPaths';
import { StatusIndicator } from './mp-connect-card/StatusIndicator';
import { InfoSection } from './mp-connect-card/InfoSection';
import { ConnectAction } from './mp-connect-card/ConnectAction';
import { useMPConnect } from './mp-connect-card/useMPConnect';
import { MPFeesSection } from './mp-connect-card/MPFeesSection';
import { MPConnectCardSkeleton } from './MPConnectCardSkeleton';

const t = ES_AR;

interface MPConnectCardProps {
  complexId: string;
  province: string;
}

// Without this, a failed `mp/status` left `mpStatus` `undefined`, which reads
// exactly like "not connected" (`connected: mpStatus?.connected ?? false`) —
// the owner sees a disabled "Conectar" button forever and no indication that
// anything actually went wrong.
function MPConnectCardError({ onRetry }: { onRetry: () => void }) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 py-8">
      <AlertCircle className="text-text-tertiary size-8" />
      <p className="text-text-tertiary text-sm">{t.common.error}</p>
      <Button variant="outline" size="sm" onClick={onRetry}>
        {t.common.refresh}
      </Button>
    </div>
  );
}

// The `mp/status` loading/error/connected states, split out so `MPConnectCard`
// can always render `MPFeesSection` underneath regardless of which one is
// active — the owner deciding how to accredit money doesn't require having
// connected an account, or `mp/status` having answered, yet.
function MPConnectCardStatus({ complexId }: { complexId: string }) {
  const {
    isLoading,
    isError,
    refetch,
    connected,
    reconnectRequired,
    mpUserId,
    authUrl,
    handleConnectClick,
    showDisconnect,
    setShowDisconnect,
    disconnectMutation,
  } = useMPConnect(complexId);

  if (isLoading) {
    return <MPConnectCardSkeleton />;
  }

  if (isError) {
    return (
      <MPConnectCardError
        onRetry={() => {
          void refetch();
        }}
      />
    );
  }

  return (
    <>
      <StatusIndicator connected={connected} reconnectRequired={reconnectRequired} mpUserId={mpUserId} />
      <InfoSection connected={connected} reconnectRequired={reconnectRequired} />
      <ConnectAction
        connected={connected}
        reconnectRequired={reconnectRequired}
        authUrl={authUrl}
        onConnectClick={handleConnectClick}
        onDisconnectClick={() => {
          setShowDisconnect(true);
        }}
      />

      <ConfirmDialog
        open={showDisconnect}
        onClose={() => {
          setShowDisconnect(false);
        }}
        title={t.mp.disconnect}
        description={t.mp.disconnectConfirm}
        onConfirm={() => {
          disconnectMutation.mutate();
        }}
        isLoading={disconnectMutation.isPending}
        variant="destructive"
      />
    </>
  );
}

export function MPConnectCard({ complexId, province }: MPConnectCardProps) {
  return (
    <div className="space-y-5">
      <MPConnectCardStatus complexId={complexId} />
      <MPFeesSection province={province} />
      {/* The release period is a setting of the owner's Mercado Pago account, not
          of Vibe: the fees table above depends on it, and this is how to change it. */}
      <p className="text-xs">
        <a
          href={landingTutorialUrl('plazo-de-acreditacion-mercado-pago')}
          target="_blank"
          rel="noopener noreferrer"
          className="text-primary-400 underline"
        >
          {t.mp.releasePeriodTutorial}
        </a>
      </p>
    </div>
  );
}
