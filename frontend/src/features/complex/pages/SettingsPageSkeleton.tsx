import { useSearchParams } from 'react-router-dom';
import { PageHeaderSkeleton } from '@/shared/components/common/PageHeaderSkeleton';
import { SectionNavSkeleton } from '@/shared/components/common/section-nav/SectionNavSkeleton';
import { SectionTabsSkeleton } from '@/shared/components/common/section-nav/SectionTabsSkeleton';
import { SECTION_LAYOUT_CLASS, SECTION_PANEL_CLASS } from '@/shared/components/common/section-nav/sectionNavLayout';
import { ES_AR } from '@/shared/i18n/es_AR';
import { ComplexFormSkeleton } from '../components/ComplexFormSkeleton';
import { InstagramConnectCardSkeleton } from '../components/InstagramConnectCardSkeleton';
import { MPConnectCardSkeleton } from '../components/MPConnectCardSkeleton';
import { MPFeesSectionSkeleton } from '../components/mp-connect-card/MPFeesSectionSkeleton';
import { ScheduleConfigSkeleton } from '../components/schedule-config/ScheduleConfigSkeleton';
import { TABS, resolveTab, type TabValue } from './settings/tabs';

const t = ES_AR;

/** The loading shape of one tab's content; the page skeleton holds the one `role="status"`. */
function PanelSkeleton({ tab }: { tab: TabValue }) {
  if (tab === 'general') return <ComplexFormSkeleton />;
  if (tab === 'schedules') return <ScheduleConfigSkeleton live={false} />;
  if (tab === 'instagram') return <InstagramConnectCardSkeleton live={false} />;
  return (
    <div className="space-y-5">
      <MPConnectCardSkeleton live={false} />
      <MPFeesSectionSkeleton />
    </div>
  );
}

/**
 * What `SettingsPage` draws while its route chunk loads: the mobile-only
 * title, the section list (from `lg`) or tab strip (below it), and the
 * content panel of the tab the URL names.
 */
export function SettingsPageSkeleton() {
  const [searchParams] = useSearchParams();
  const tab = resolveTab(searchParams.get('tab'), undefined);

  return (
    <div role="status" aria-label={t.common.loading}>
      <PageHeaderSkeleton titleWidth="w-36" />
      <div className={SECTION_LAYOUT_CLASS}>
        <SectionNavSkeleton count={TABS.length} />
        <SectionTabsSkeleton count={TABS.length} />
        <div className={SECTION_PANEL_CLASS}>
          <PanelSkeleton tab={tab} />
        </div>
      </div>
    </div>
  );
}
