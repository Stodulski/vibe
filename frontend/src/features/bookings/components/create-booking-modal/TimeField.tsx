import { FormField } from '@/shared/components/common/FormField';
import { FieldRequirement } from '@/shared/components/common/FieldRequirement';
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from '@/shared/components/ui/select';
import { ES_AR } from '@/shared/i18n/es_AR';
import type { UseFormSetValue, FieldErrors } from 'react-hook-form';
import type { CreateBookingDto } from '../../schemas/booking.schema';
import type { SlotGroups } from './slotGroups';

const t = ES_AR;

function timePlaceholder(courtId: string | undefined, date: string | undefined, timeSlots: string[]) {
  if (!courtId && !date) return t.bookings.selectDateAndCourt;
  if (!date) return t.bookings.selectDateFirst;
  if (!courtId) return t.bookings.selectCourt;
  if (timeSlots.length === 0) return t.publicBooking.noAvailableSlots;
  return '--:--';
}

/**
 * The day's opening hours first; the owner can still book outside them (a
 * match after closing), so those times follow, apart and labelled.
 */
function TimeOptions({ inHours, outsideHours }: SlotGroups) {
  return (
    <SelectContent>
      {inHours.map((slot) => (
        <SelectItem key={slot} value={slot}>
          {slot}
        </SelectItem>
      ))}
      {outsideHours.length > 0 && (
        <>
          {inHours.length > 0 && <SelectSeparator />}
          <SelectGroup>
            <SelectLabel>{t.bookings.outsideOpeningHours}</SelectLabel>
            {outsideHours.map((slot) => (
              <SelectItem key={slot} value={slot}>
                {slot}
              </SelectItem>
            ))}
          </SelectGroup>
        </>
      )}
    </SelectContent>
  );
}

export function TimeField({
  courtId,
  date,
  startTime,
  slotGroups,
  setValue,
  errors,
}: {
  courtId: string | undefined;
  date: string | undefined;
  startTime: string | undefined;
  slotGroups: SlotGroups;
  setValue: UseFormSetValue<CreateBookingDto>;
  errors: FieldErrors<CreateBookingDto>;
}) {
  const { inHours, outsideHours } = slotGroups;
  const timeSlots = [...inHours, ...outsideHours];
  return (
    <FormField
      label={
        <>
          {t.bookings.time}
          <FieldRequirement required />
        </>
      }
      htmlFor="booking-start-time"
      error={errors.start_time?.message}
    >
      <Select
        {...(startTime !== undefined ? { value: startTime } : {})}
        onValueChange={(v) => {
          setValue('start_time', v);
        }}
        disabled={!courtId || !date || timeSlots.length === 0}
      >
        <SelectTrigger id="booking-start-time">
          <SelectValue placeholder={timePlaceholder(courtId, date, timeSlots)} />
        </SelectTrigger>
        <TimeOptions inHours={inHours} outsideHours={outsideHours} />
      </Select>
    </FormField>
  );
}
