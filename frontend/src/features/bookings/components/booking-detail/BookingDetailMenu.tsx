import { MoreHorizontal, UserX, UserCheck, Ban, CalendarX } from 'lucide-react';
import { LoadingButton } from '@/shared/components/common/LoadingButton';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/shared/components/ui/dropdown-menu';
import { ES_AR } from '@/shared/i18n/es_AR';
import type { BookingSecondaryActionProps } from './secondaryActions';

const t = ES_AR;

/** The menu closes on the press, so its trigger is what shows the request running. */
function MenuTrigger({ pending }: { pending: boolean }) {
  return (
    <DropdownMenuTrigger asChild>
      <LoadingButton variant="ghost" size="icon-sm" aria-label={t.common.rowActionsLabel} loading={pending}>
        <MoreHorizontal className="size-4" />
      </LoadingButton>
    </DropdownMenuTrigger>
  );
}

export function BookingDetailMenu({
  booking,
  canMarkNoShow,
  canMarkAttended,
  canCancel,
  onNoShow,
  onAttended,
  onCancel,
  isSeries = false,
  onEndSeries,
  pendingAttendance,
}: BookingSecondaryActionProps) {
  return (
    <DropdownMenu>
      <MenuTrigger pending={!!pendingAttendance} />
      <DropdownMenuContent align="end">
        {canMarkNoShow && (
          <DropdownMenuItem
            onClick={() => {
              onNoShow(booking);
            }}
          >
            <UserX className="size-3.5" />
            {t.bookings.statuses.no_show}
          </DropdownMenuItem>
        )}
        {canMarkAttended && (
          <DropdownMenuItem
            onClick={() => {
              onAttended(booking);
            }}
          >
            <UserCheck className="size-3.5" />
            {t.bookings.statuses.completed}
          </DropdownMenuItem>
        )}
        {canCancel && (
          <DropdownMenuItem
            variant="destructive"
            onClick={() => {
              onCancel(booking);
            }}
          >
            <Ban className="size-3.5" />
            {isSeries ? t.bookings.series.cancelOne : t.bookings.cancel}
          </DropdownMenuItem>
        )}
        {onEndSeries && (
          <DropdownMenuItem variant="destructive" onClick={onEndSeries}>
            <CalendarX className="size-3.5" />
            {t.bookings.series.endFromHere}
          </DropdownMenuItem>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
