import { ShieldCheck } from 'lucide-react';
import { ES_AR } from '@/shared/i18n/es_AR';

const t = ES_AR;

function describe(connected: boolean, reconnectRequired: boolean): string {
  if (reconnectRequired) return connected ? t.mp.renewalRefusedDescription : t.mp.reconnectRequiredDescription;
  return connected ? t.serviceFee.ownerInfo : t.mp.connectDescription;
}

export function InfoSection({ connected, reconnectRequired }: { connected: boolean; reconnectRequired: boolean }) {
  return (
    <div className="space-y-3">
      <p className="text-text-secondary text-xs">{describe(connected, reconnectRequired)}</p>

      {/* A line of reassurance, not a control. Bordered, filled and in the
          brand colour, it wore the secondary button's whole costume while
          doing nothing when pressed. */}
      <p className="text-primary-400 flex items-center gap-2 text-xs font-medium">
        <ShieldCheck className="size-3.5 shrink-0" />
        {t.serviceFee.zeroCost}
      </p>

      {(!connected || reconnectRequired) && <p className="text-micro text-text-tertiary">{t.serviceFee.ownerInfo}</p>}
    </div>
  );
}
