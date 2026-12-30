import { Button } from '@/shared/components/ui/button';
import { LoadingButton } from '@/shared/components/common/LoadingButton';
import { ES_AR } from '@/shared/i18n/es_AR';
import { showsSecondaryButtons, type BookingSecondaryActionProps, type PendingAttendance } from './secondaryActions';

const t = ES_AR;

/** One attendance mark: it spins while it is being saved, and waits while the other one is. */
function AttendanceButton({
  mark,
  pending,
  onClick,
  children,
}: {
  mark: NonNullable<PendingAttendance>;
  pending: PendingAttendance | undefined;
  onClick: () => void;
  children: string;
}) {
  return (
    <LoadingButton type="button" variant="outline" loading={pending === mark} disabled={!!pending} onClick={onClick}>
      {children}
    </LoadingButton>
  );
}

/**
 * The secondary actions as footer buttons: the destructive ones first (they sit
 * at the left of the footer), then "No se presentó" and "Se presentó". Renders nothing when
 * there is none or when they belong in the menu.
 */
export function BookingSecondaryActions({
  booking,
  canMarkNoShow,
  canMarkAttended,
  canCancel,
  onNoShow,
  onAttended,
  onCancel,
  isSeries,
  onEndSeries,
  pendingAttendance,
}: BookingSecondaryActionProps) {
  if (!showsSecondaryButtons({ canMarkNoShow, canMarkAttended, canCancel, onEndSeries })) return null;

  return (
    <div className="flex flex-col gap-2 sm:flex-row sm:gap-3 [&>button]:w-full sm:[&>button]:w-auto">
      {canCancel && (
        <Button
          type="button"
          variant="destructive-outline"
          disabled={!!pendingAttendance}
          onClick={() => {
            onCancel(booking);
          }}
        >
          {isSeries ? t.bookings.series.cancelOne : t.bookings.cancel}
        </Button>
      )}
      {onEndSeries && (
        <Button type="button" variant="destructive-outline" onClick={onEndSeries} disabled={!!pendingAttendance}>
          {t.bookings.series.endFromHere}
        </Button>
      )}
      {canMarkNoShow && (
        <AttendanceButton
          mark="no_show"
          pending={pendingAttendance}
          onClick={() => {
            onNoShow(booking);
          }}
        >
          {t.bookings.statuses.no_show}
        </AttendanceButton>
      )}
      {canMarkAttended && (
        <AttendanceButton
          mark="attended"
          pending={pendingAttendance}
          onClick={() => {
            onAttended(booking);
          }}
        >
          {t.bookings.statuses.completed}
        </AttendanceButton>
      )}
    </div>
  );
}
