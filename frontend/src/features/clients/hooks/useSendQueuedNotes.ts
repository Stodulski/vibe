import { useCallback } from 'react';
import { useQueryClient, type QueryClient } from '@tanstack/react-query';
import { clientsApi } from '../api/clients.api';
import type { UpdateClientRequest } from '@/shared/types/api.types';

export interface UpdateClientVariables {
  clientId: string;
  data: UpdateClientRequest;
}

/** The queue the updates of a complex's clients run in. */
export const updateScopeId = (complexId: string) => `client-update:${complexId}`;

/**
 * Sends the notes still waiting behind an older save, for a page that may be
 * closing: the queue would never reach them. The queue is left as it is, so on a
 * page that stays the newest note is still the last one to land.
 */
function sendQueuedNotes(queryClient: QueryClient, complexId: string) {
  const newest = new Map<string, UpdateClientRequest>();
  for (const { options, state } of queryClient.getMutationCache().getAll()) {
    if (options.scope?.id !== updateScopeId(complexId) || !state.isPaused) continue;
    const { clientId, data } = state.variables as UpdateClientVariables;
    if (data.notes !== undefined) newest.set(clientId, data);
  }
  for (const [clientId, data] of newest) {
    // The queued save reports its own failure.
    clientsApi.update(complexId, clientId, data).catch(() => undefined);
  }
}

export function useSendQueuedNotes(complexId: string) {
  const queryClient = useQueryClient();
  return useCallback(() => {
    sendQueuedNotes(queryClient, complexId);
  }, [queryClient, complexId]);
}
