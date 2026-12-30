import type { ReactNode } from 'react';
import { Sheet, SheetContent } from '@/shared/components/ui/sheet';
import { useOutsideClickGrace } from '@/shared/hooks/useOutsideClickGrace';
import { useClient } from '../hooks/useClient';
import type { Client } from '@/shared/types/api.types';
import { ClientDetailHeader } from './client-detail/ClientDetailHeader';
import { ClientContactInfo } from './client-detail/ClientContactInfo';
import { ClientDetailStats } from './client-detail/ClientDetailStats';
import { ClientDetailNotes } from './client-detail/ClientDetailNotes';
import { ClientRecentBookings } from './client-detail/ClientRecentBookings';
import { ClientDetailPreview } from './client-detail/ClientDetailPreview';
import { BookingDetailModals } from '@/features/bookings';
import { getClientAttendance } from './client-detail/clientDetailUtils';
import { useClientNotes } from './client-detail/useClientNotes';
import { useClientBookingDetail } from '../hooks/useClientBookingDetail';

interface ClientDetailProps {
  open: boolean;
  onClose: () => void;
  client: Client | null;
  complexId: string;
  onBlock: (client: Client) => void;
  /** Who was pressed, when `client` is still loading. */
  preview?: { id: string; name: string } | null | undefined;
}

/** Contact, figures and notes: what the drawer knows before the bookings arrive. */
function ClientOverview({ client, children }: { client: Client; children: ReactNode }) {
  return (
    <div className="shrink-0 space-y-6">
      <ClientContactInfo client={client} />
      <ClientDetailStats
        totalBookings={client.total_bookings}
        noShows={client.no_shows}
        attendance={getClientAttendance(client)}
      />
      {children}
    </div>
  );
}

export function ClientDetail({ open, onClose, client, complexId, onBlock, preview }: ClientDetailProps) {
  // Not gated on `open`: the content has to last through the closing slide.
  const { data: detail, isError, isFetching, refetch } = useClient(complexId, client?.id ?? preview?.id ?? null);
  const onPointerDownOutside = useOutsideClickGrace(open);
  const c = detail?.client ?? client;
  const { notes, isSaving, saveError, onNotesChange, retrySave } = useClientNotes(complexId, c);
  const bookingDetail = useClientBookingDetail(complexId, c?.id ?? '');

  if (!c && !preview) return null;

  const retry = () => {
    void refetch();
  };

  return (
    <Sheet
      open={open}
      onOpenChange={(v) => {
        if (!v) onClose();
      }}
    >
      <SheetContent
        side="right"
        className="sm:max-w-lg"
        showCloseButton={false}
        onPointerDownOutside={onPointerDownOutside}
      >
        {c ? (
          <>
            <ClientDetailHeader
              client={c}
              fullName={`${c.first_name} ${c.last_name}`}
              isBlocked={c.is_blocked}
              onBlock={onBlock}
            />

            <div className="flex min-h-0 flex-1 flex-col px-6 pt-2">
              <ClientOverview client={c}>
                <ClientDetailNotes
                  notes={notes}
                  isSaving={isSaving}
                  saveError={saveError}
                  onChange={onNotesChange}
                  onRetry={retrySave}
                />
              </ClientOverview>
              <ClientRecentBookings
                bookings={detail?.recent_bookings ?? []}
                isPending={!detail}
                // A failed background refetch keeps the bookings already shown.
                isError={isError && !detail}
                retrying={isFetching}
                onRetry={retry}
                onSelect={bookingDetail.handleSelectBooking}
                className="mt-6 min-h-0 flex-1"
              />
            </div>

            <BookingDetailModals detail={bookingDetail} complexId={complexId} hideClient />
          </>
        ) : (
          preview && <ClientDetailPreview name={preview.name} isError={isError} retrying={isFetching} onRetry={retry} />
        )}
      </SheetContent>
    </Sheet>
  );
}
