import { useMemo } from 'react';
import { ConfirmDialog } from '@/shared/components/common/ConfirmDialog';
import { cn } from '@/shared/lib/utils';
import { ES_AR } from '@/shared/i18n/es_AR';
import { COURT_CARD_BODY_CLASS, COURT_CARD_CLASS } from './courtLayout';
import { CardHeader } from './court-card/CardHeader';
import { PriceSummary } from './court-card/PriceSummary';
import { CardActions } from './court-card/CardActions';
import { getPriceRange } from './court-card/priceRange';
import { DeactivateCourtDialog } from './court-card/DeactivateCourtDialog';
import { useCourtRowActions } from './court-card/useCourtRowActions';
import type { CourtWithPrices } from '@/shared/types/api.types';

const t = ES_AR;

interface CourtCardProps {
  court: CourtWithPrices;
  complexId: string;
  onEdit: (court: CourtWithPrices) => void;
  onPrices: (court: CourtWithPrices) => void;
}

export function CourtCard({ court, complexId, onEdit, onPrices }: CourtCardProps) {
  const priceRange = useMemo(() => getPriceRange(court.prices), [court.prices]);
  const actions = useCourtRowActions(court, complexId);

  return (
    <>
      <div
        className={cn(
          // `bg-bg-subtle` is what every other `rounded-2xl border` card in
          // the app sits on; this one had no background at all and was reading
          // as an outline drawn on the page. The price chips are `bg-elevated`,
          // one step up, so they still read as sitting on the card.
          COURT_CARD_CLASS,
          'group transition-[border-color,opacity]',
          court.is_active ? 'border-border-subtle' : 'border-border-subtle/50 opacity-60',
        )}
      >
        <div className={COURT_CARD_BODY_CLASS}>
          <CardHeader
            court={court}
            onToggleActive={actions.handleToggleActive}
            isTogglePending={actions.isTogglePending}
          />
          <div className="mt-4">
            <PriceSummary {...priceRange} />
          </div>
        </div>

        <CardActions
          courtName={court.name}
          onEdit={() => {
            onEdit(court);
          }}
          onPrices={() => {
            onPrices(court);
          }}
          onDelete={() => {
            actions.setDeleteOpen(true);
          }}
        />
      </div>

      <DeactivateCourtDialog courtName={court.name} actions={actions} />

      <ConfirmDialog
        open={actions.deleteOpen}
        onClose={() => {
          actions.setDeleteOpen(false);
        }}
        onConfirm={actions.handleDelete}
        title={t.courts.delete}
        description={t.courts.deleteConfirm}
        confirmLabel={t.common.delete}
        variant="destructive"
        isLoading={actions.isDeleting}
      />
    </>
  );
}
