import { useState, useRef, useCallback, useEffect } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { ES_AR } from '@/shared/i18n/es_AR';
import { getHttpErrorMessage } from '@/shared/lib/utils';
import { queryKeys } from '@/shared/lib/queryKeys';
import { useSendQueuedNotes } from '../../hooks/useSendQueuedNotes';
import { useUpdateClient } from '../../hooks/useUpdateClient';
import type { Client } from '@/shared/types/api.types';

const t = ES_AR;
const AUTOSAVE_DELAY_MS = 800;

/**
 * The autosave debounce. Leaving (another client, or unmounting) sends what it
 * was still holding, to the client it was typed for, instead of dropping it.
 * So does closing or hiding the tab, after which no timer is sure to run:
 * `onLeave` then follows the save.
 */
function useDebouncedSave(
  shownClientId: string | undefined,
  save: (value: string, clientId: string) => void,
  onLeave: () => void,
) {
  const debounceRef = useRef<ReturnType<typeof setTimeout>>(undefined);
  const pendingRef = useRef<{ value: string; clientId: string } | undefined>(undefined);

  const flush = useCallback(() => {
    clearTimeout(debounceRef.current);
    const pending = pendingRef.current;
    if (!pending) return;
    pendingRef.current = undefined;
    save(pending.value, pending.clientId);
  }, [save]);

  useEffect(() => flush, [shownClientId, flush]);

  useEffect(() => {
    const leave = () => {
      flush();
      onLeave();
    };
    const onVisibilityChange = () => {
      if (document.visibilityState === 'hidden') leave();
    };
    document.addEventListener('visibilitychange', onVisibilityChange);
    window.addEventListener('pagehide', leave);
    return () => {
      document.removeEventListener('visibilitychange', onVisibilityChange);
      window.removeEventListener('pagehide', leave);
    };
  }, [flush, onLeave]);

  const schedule = useCallback(
    (value: string, clientId: string) => {
      clearTimeout(debounceRef.current);
      pendingRef.current = { value, clientId };
      debounceRef.current = setTimeout(flush, AUTOSAVE_DELAY_MS);
    },
    [flush],
  );

  return { schedule };
}

/** The draft a client is shown with: a note that failed to save wins over the stored one. */
function useUnsavedNote(complexId: string) {
  const queryClient = useQueryClient();
  return useCallback(
    (clientId: string | undefined) =>
      clientId ? queryClient.getQueryData<string>(queryKeys.unsavedClientNote(complexId, clientId)) : undefined,
    [queryClient, complexId],
  );
}

export function useClientNotes(complexId: string, client: Client | null | undefined) {
  const updateClient = useUpdateClient(complexId);
  const { mutate } = updateClient;
  const unsavedNote = useUnsavedNote(complexId);
  // Initial notes come directly from the first `client` seen (mirrors the
  // original mount-time effect run).
  const [notes, setNotes] = useState(() => unsavedNote(client?.id) ?? client?.notes ?? '');
  const [saveError, setSaveError] = useState<string | undefined>(() =>
    unsavedNote(client?.id) === undefined ? undefined : t.clients.notesSaveError,
  );
  // The client on screen, so a late response never lands on another one.
  const shownClientIdRef = useRef(client?.id);
  useEffect(() => {
    shownClientIdRef.current = client?.id;
  }, [client?.id]);

  // Adjust local notes state only when a different CLIENT arrives (a new
  // client selected). Comparing `client.id` instead of the object reference
  // matters: `useUpdateClient`'s onSuccess invalidates `clients.detail`,
  // which refetches and hands back a new `client` reference for the SAME
  // client. Resetting on every reference would overwrite whatever the
  // person is typing mid-debounce with the (now stale) server value.
  const [prevClientId, setPrevClientId] = useState(client?.id);
  if (client?.id !== prevClientId) {
    setPrevClientId(client?.id);
    const unsaved = unsavedNote(client?.id);
    setSaveError(unsaved === undefined ? undefined : t.clients.notesSaveError);
    if (client) setNotes(unsaved ?? client.notes ?? '');
  }

  const saveNotes = useCallback(
    (value: string, clientId: string) => {
      setSaveError(undefined);
      mutate(
        { clientId, data: { notes: value.trim() } },
        {
          onSuccess: () => {
            toast.success(t.clients.notesUpdated);
          },
          // Keep the typed draft as-is (it already lives in `notes`, set by
          // `onNotesChange` below) and surface an inline, retryable error
          // instead of silently discarding the failed save.
          // After leaving, the toast in `useUpdateClient` is what reports it.
          onError: (error) => {
            if (shownClientIdRef.current !== clientId) return;
            setSaveError(getHttpErrorMessage(error, t.clients.notesSaveError));
          },
        },
      );
    },
    [mutate],
  );

  const { schedule } = useDebouncedSave(client?.id, saveNotes, useSendQueuedNotes(complexId));

  const onNotesChange = useCallback(
    (value: string) => {
      setNotes(value);
      if (!client) return;
      schedule(value, client.id);
    },
    [client, schedule],
  );

  // What the field holds is what a retry is for.
  const retrySave = useCallback(() => {
    if (client) saveNotes(notes, client.id);
  }, [client, notes, saveNotes]);

  return {
    notes,
    isSaving: updateClient.isPending && updateClient.variables.clientId === client?.id,
    saveError,
    onNotesChange,
    retrySave,
  };
}
