import { useCallback, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useClientActions, useClient } from '@/features/clients';
import { queryKeys } from '@/shared/lib/queryKeys';
import type { Client, TopClient } from '@/shared/types/api.types';

/**
 * Opens/manages a client's detail sheet (+ its block action) directly on the
 * dashboard, so clicking a row in "Top clientes" doesn't have to leave the
 * page — reuses the exact same modals/actions the /clients page is built on.
 *
 * Takes a resolved `complexId` — both callers (`TodayBookings`,
 * `ClientInsightsCard`) only ever mount once the dashboard has one, so
 * there's no "no complex yet" state here to fall back for.
 */
export function useDashboardClientDetail(complexId: string) {
  const queryClient = useQueryClient();

  const invalidateDashboardClients = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: queryKeys.dashboard.clients(complexId) });
  }, [queryClient, complexId]);

  const actions = useClientActions(complexId, invalidateDashboardClients);

  // TopClient (the dashboard's own leaner projection) is missing most Client
  // fields, so it can't seed a placeholder `Client` the way a full grid row
  // can. The drawer opens on its name, and the record is read from the same
  // cache `ClientDetail`'s own `useClient(complexId, id)` fills.
  const [topClient, setTopClient] = useState<TopClient | null>(null);
  const { data: topClientDetail } = useClient(complexId, topClient?.id ?? null);

  const handleSelectTopClient = useCallback(
    (next: TopClient) => {
      setTopClient(next);
      actions.setDetailOpen(true);
    },
    [actions],
  );

  // Closing keeps the selection, so the drawer slides away with its content;
  // the next pick replaces it.
  const handleSelectClient = useCallback(
    (client: Client) => {
      setTopClient(null);
      actions.handleSelectClient(client);
    },
    [actions],
  );

  const selectedClient = topClient ? (topClientDetail?.client ?? null) : actions.selectedClient;

  return { ...actions, selectedClient, preview: topClient, handleSelectClient, handleSelectTopClient };
}
