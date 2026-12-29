import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { clientsApi } from '../api/clients.api';
import { queryKeys } from '@/shared/lib/queryKeys';
import { ES_AR } from '@/shared/i18n/es_AR';
import { getHttpErrorMessage } from '@/shared/lib/utils';
import type { ClientDetailResponse, UpdateClientRequest } from '@/shared/types/api.types';

const t = ES_AR;

export function useUpdateClient(complexId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    // One queue per complex: an older save must never land after a newer one.
    scope: { id: `client-update:${complexId}` },
    mutationFn: ({ clientId, data }: { clientId: string; data: UpdateClientRequest }) =>
      clientsApi.update(complexId, clientId, data),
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
      queryClient.removeQueries({ queryKey: queryKeys.unsavedClientNote(complexId, variables.clientId) });
      void queryClient.invalidateQueries({
        queryKey: queryKeys.clients.byComplex(complexId),
      });
      void queryClient.invalidateQueries({
        queryKey: queryKeys.clients.detail(complexId, variables.clientId),
      });
    },
    onError: (error: unknown, { clientId, data }, context) => {
      if (data.notes !== undefined) {
        queryClient.setQueryData(queryKeys.unsavedClientNote(complexId, clientId), data.notes);
        const queryKey = queryKeys.clients.detail(complexId, clientId);
        // Roll back only our own write: a later save may have replaced it.
        if (context?.previous && queryClient.getQueryData(queryKey) === context.written) {
          queryClient.setQueryData(queryKey, context.previous);
        }
        void queryClient.invalidateQueries({ queryKey });
      }
      toast.error(getHttpErrorMessage(error, t.clients.updateError));
    },
  });
}
