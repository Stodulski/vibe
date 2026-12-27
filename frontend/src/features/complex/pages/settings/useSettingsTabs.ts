import { useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import { noop, useQueryClient } from '@tanstack/react-query';
import { queryKeys } from '@/shared/lib/queryKeys';
import { complexApi } from '@/features/complex';
import { useInstagramStatus } from '../../hooks/useInstagram';
import { INSTAGRAM_TAB, TABS, resolveTab, type TabValue } from './tabs';
import type { Complex } from '@/shared/types/api.types';

// The active tab is derived from `?tab=` on every render rather than copied
// into its own `useState` — a `useState(initialTab)` only reads the URL
// once, so the browser's back/forward buttons (which change `searchParams`
// without going through `handleTabChange`) would leave the tab stuck on
// whatever it was when the component first mounted.
export function useSettingsTabs(complex: Complex | null | undefined) {
  const [searchParams, setSearchParams] = useSearchParams();
  const { data: instagram } = useInstagramStatus(complex?.id);
  const activeTab = resolveTab(searchParams.get('tab'), instagram?.enabled);
  const tabs = instagram?.enabled ? [...TABS, INSTAGRAM_TAB] : TABS;

  // Prefetch schedules so the tab loads instantly
  const queryClient = useQueryClient();
  useEffect(() => {
    if (complex?.slug) {
      queryClient
        .query({
          queryKey: queryKeys.complexes.schedules(complex.id),
          queryFn: ({ signal }) => complexApi.getPublicComplex(complex.slug, signal),
          staleTime: 10 * 60 * 1000,
        })
        .catch(noop);
    }
  }, [complex?.id, complex?.slug, queryClient]);

  const handleTabChange = (tab: TabValue) => {
    setSearchParams(tab === 'general' ? {} : { tab }, { replace: true });
  };

  return { tabs, activeTab, handleTabChange };
}
