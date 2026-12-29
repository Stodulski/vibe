import { useCallback } from 'react';
import { useMutation, useQueryClient, type QueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { clientsApi } from '../api/clients.api';
import { queryKeys } from '@/shared/lib/queryKeys';
import { ES_AR } from '@/shared/i18n/es_AR';
import { getHttpErrorMessage } from '@/shared/lib/utils';
import type { ClientDetailResponse, UpdateClientRequest } from '@/shared/types/api.types';

const t = ES_AR;

interface UpdateClientVariables {
  clientId: string;
  data: UpdateClientRequest;
}

const updateScopeId = (complexId: string) => `client-update:${complexId}`;

/**
 * Whether another note of this client is still to be answered. Saves run one at
 * a time, so while one settles any other pending note is a newer one: it already
 * owns what the screen shows, and refreshes the client when it settles.
 */
function hasNewerNote(queryClient: QueryClient, scopeId: string, { clientId, data }: UpdateClientVariables): boolean {
  const pendingNotes = queryClient.isMutating({
    predicate: ({ options, state }) => {
      const variables = state.variables as UpdateClientVariables | undefined;
      return options.scope?.id === scopeId && variables?.clientId === clientId && variables.data.notes !== undefined;
    },
  });
  // The one settling is still counted as pending.
  return pendingNotes > (data.notes === undefined ? 0 : 1);
}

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

export function useUpdateClient(complexId: string) {
  const queryClient = useQueryClient();
  const scopeId = updateScopeId(complexId);

  return useMutation({
    // One queue per complex: an older save must never land after a newer one.
    scope: { id: scopeId },
    mutationFn: ({ clientId, data }: UpdateClientVariables) => clientsApi.update(complexId, clientId, data),
    // A note is shown as saved right away: coming back to the client before the
    // answer must not offer the old text to type over.
    onMutate: async ({ clientId, data }) => {
      const { notes } = data;
      if (notes === undefined) return undefined;
      queryClient.removeQueries({ queryKey: queryKeys.unsavedClientNote(complexId, clientId) });
      const queryKey = queryKeys.clients.detail(complexId, clientId);
      await queryClient.cancelQueries({ queryKey });
      const previous = queryClient.getQueryData<ClientDetailResponse>(queryKey);
      const written = previous
        ? queryClient.setQueryData<ClientDetailResponse>(queryKey, {
            ...previous,
            client: { ...previous.client, notes },
          })
        : undefined;
      return { previous, written };
    },
    onSuccess: (_data, variables) => {
      if (hasNewerNote(queryClient, scopeId, variables)) return;
      queryClient.removeQueries({ queryKey: queryKeys.unsavedClientNote(complexId, variables.clientId) });
      void queryClient.invalidateQueries({
        queryKey: queryKeys.clients.byComplex(complexId),
      });
      void queryClient.invalidateQueries({
        queryKey: queryKeys.clients.detail(complexId, variables.clientId),
      });
    },
    onError: (error: unknown, { clientId, data }, context) => {
      if (data.notes !== undefined && !hasNewerNote(queryClient, scopeId, { clientId, data })) {
        // Kept until it is saved, however long the person takes to come back.
        queryClient.setQueryDefaults(queryKeys.unsavedClientNote(complexId, clientId), { gcTime: Infinity });
        queryClient.setQueryData(queryKeys.unsavedClientNote(complexId, clientId), data.notes);
        const queryKey = queryKeys.clients.detail(complexId, clientId);
        // Roll back only our own write: a later save may have replaced it.
        if (context?.previous && queryClient.getQueryData(queryKey) === context.written) {
          queryClient.setQueryData(queryKey, context.previous);
        }
        // The detail and the list: an older save may have landed without refreshing them.
        void queryClient.invalidateQueries({ queryKey: queryKeys.clients.byComplex(complexId) });
      }
      toast.error(getHttpErrorMessage(error, t.clients.updateError));
    },
  });
}
