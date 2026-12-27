import { SectionFooter, SectionFooterCancel, SectionFooterSubmit } from '@/shared/components/common/SectionFooter';
import { ES_AR } from '@/shared/i18n/es_AR';
import { formatMoneyValue } from '@/shared/lib/money';
import { ALL_DAYS } from './days';
import type { UnpricedDays } from './usePriceConfigForm';
import type { DayType } from '@/shared/types/api.types';

const t = ES_AR;

interface UnpricedDaysNoticeProps {
  unpriced: UnpricedDays;
  pending: boolean;
  onFill: () => void;
  onSaveAnyway: () => void;
}

/** "Martes, miércoles y jueves": the days in week order, joined the way a sentence reads. */
function dayList(days: DayType[]): string {
  const labels = ALL_DAYS.filter(({ value }) => days.includes(value)).map(({ label }) => label.toLowerCase());
  const text = new Intl.ListFormat('es-AR', { style: 'long', type: 'conjunction' }).format(labels);
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/**
 * Takes the footer's place when a save would leave open days unbookable:
 * says which days, and offers the rate already typed for them. Copying it is
 * the primary action because a club charging the same every day is the
 * common case; keeping them empty stays one tap away for a day priced later.
 */
export function UnpricedDaysNotice({ unpriced, pending, onFill, onSaveAnyway }: UnpricedDaysNoticeProps) {
  return (
    <div role="alert" className="space-y-3">
      <p className="text-text-primary text-sm">{t.courts.unpricedDaysWarning(dayList(unpriced.days))}</p>
      <SectionFooter>
        <SectionFooterCancel disabled={pending} onClick={onSaveAnyway}>
          {t.courts.saveWithUnpricedDays}
        </SectionFooterCancel>
        <SectionFooterSubmit type="button" pending={pending} onClick={onFill}>
          {t.courts.fillUnpricedDays(`$${formatMoneyValue(unpriced.price)}`)}
        </SectionFooterSubmit>
      </SectionFooter>
    </div>
  );
}
