import { BOOKING_MESSAGES } from '../../../messages';
import { DURATION_OPTIONS } from '../../../components/court-selector/constants';
import type { DurationMinutes, Sport } from '../../../api/types';
import { ChoiceWheel } from '../../../components/choice-wheel/ChoiceWheel';
import { DurationDial } from '../../../components/choice-wheel/DurationDial';
import { durationLabel } from '../../../components/choice-wheel/dialMath';
import { SportGlyph } from '../../../components/choice-wheel/SportGlyph';
import { StepBreadcrumbs, type Crumb } from '@vibe/ui';
import { useHasChanged } from '../../../hooks/useHasChanged';
import { useBookingSteps, type StepId } from './useBookingSteps';

const t = BOOKING_MESSAGES;

interface BookingStepsProps {
  availableSports: Sport[];
  sportFilter: Sport | null;
  onSportFilterChange: (sport: Sport | null) => void;
  duration: DurationMinutes;
  /** `null` until answered — what the duration dial starts on. */
  selectedDuration: DurationMinutes | null;
  onDurationChange: (duration: DurationMinutes) => void;
  /**
   * The hour whose court question is open, if one is. Shown as a crumb in
   * the same row as the sport and duration, so the three answers read as one
   * line; its pencil returns to the hours.
   */
  timeAnswer: string | null;
  onEditTime: () => void;
  /** Questions the URL already answered, so they open as done. */
  answeredFromUrl?: { sport: boolean; duration: boolean };
  /** The hours, rendered once every question has an answer. */
  children: React.ReactNode;
}

type CrumbId = StepId | 'time';

/** The answered steps as crumbs, plus the open hour when a court is being asked. */
function buildCrumbs(
  answered: StepId[],
  sportFilter: Sport | null,
  duration: DurationMinutes,
  timeAnswer: string | null,
): Crumb<CrumbId>[] {
  const crumbs: Crumb<CrumbId>[] = answered.map((id) =>
    id === 'sport'
      ? {
          id,
          label: t.publicBooking.stepSportLabel,
          answer: sportFilter ? t.courts.sportTypes[sportFilter] : '',
        }
      : {
          id,
          label: t.publicBooking.stepDurationLabel,
          answer: durationLabel(duration),
        },
  );
  if (timeAnswer !== null) {
    crumbs.push({ id: 'time', label: t.publicBooking.schedule, answer: timeAnswer });
  }
  return crumbs;
}

interface StepQuestionProps {
  step: StepId;
  availableSports: Sport[];
  sportFilter: Sport | null;
  selectedDuration: DurationMinutes | null;
  onSport: (sport: Sport) => void;
  onDuration: (duration: DurationMinutes) => void;
}

function StepQuestion({
  step,
  availableSports,
  sportFilter,
  selectedDuration,
  onSport,
  onDuration,
}: StepQuestionProps) {
  if (step === 'sport') {
    return (
      <ChoiceWheel
        question={t.publicBooking.stepSportQuestion}
        choices={availableSports.map((sport) => ({
          value: sport,
          label: t.courts.sportTypes[sport],
          art: <SportGlyph sport={sport} />,
        }))}
        selected={sportFilter}
        continueLabel={(choice) => `${t.publicBooking.chooseAnswer} ${choice.label}`}
        onChoose={onSport}
      />
    );
  }
  return (
    <DurationDial
      question={t.publicBooking.stepDurationQuestion}
      options={DURATION_OPTIONS}
      // The answered duration, not the one defaulted for the availability fetch
      // (see `useComplexPageState`), which would paint a default as chosen.
      selected={selectedDuration}
      onChoose={onDuration}
    />
  );
}

/**
 * The questions that come before the hours, and the hours themselves.
 *
 * One question on screen at a time, each answered with a tap that moves on.
 * The point is not fewer taps — it is more: a grid that mixes every court
 * together lets someone tap 20:00 and only then learn that the single court
 * left is not what they wanted. Asking what changes the inventory first means
 * the hours on screen are already true for what was asked.
 *
 * The date is not one of these. Every step here narrows the inventory inside
 * a day; the date chooses which day is being narrowed, and it is what people
 * sweep across most ("and tomorrow?"). It stays above, always visible.
 */
export function BookingSteps({
  availableSports,
  sportFilter,
  onSportFilterChange,
  duration,
  selectedDuration,
  onDurationChange,
  timeAnswer,
  onEditTime,
  answeredFromUrl,
  children,
}: BookingStepsProps) {
  const steps = useBookingSteps({ availableSports, duration, initiallyAnswered: answeredFromUrl });

  // Only a swap after the first render fades: not the page load, not a refetch.
  const swapped = useHasChanged(steps.activeStep);
  const swapClass = swapped ? 'animate-fade-in-scale' : undefined;

  // A question owns the screen, whether asked on the way in or re-opened
  // from a breadcrumb.
  const question = steps.activeStep && (
    <StepQuestion
      step={steps.activeStep}
      availableSports={availableSports}
      sportFilter={sportFilter}
      selectedDuration={selectedDuration}
      onSport={(value) => {
        onSportFilterChange(value);
        steps.answer('sport');
      }}
      onDuration={(value) => {
        onDurationChange(value);
        steps.answer('duration');
      }}
    />
  );

  const askedQuestion = question && (
    <div key={steps.activeStep} className={swapClass}>
      {question}
    </div>
  );

  if (question && steps.isFirstPass) return askedQuestion;

  // A re-opened question hides the hours: they belong to the answer that is
  // about to change, and the court cards even more so. Answering it drops
  // any open hour (see `useComplexPageState`) and the new grid comes back.
  const showsHours = !question;

  return (
    <div className="space-y-5">
      <StepBreadcrumbs
        crumbs={buildCrumbs(steps.answered, sportFilter, duration, question ? null : timeAnswer)}
        onEdit={(id) => {
          if (id === 'time') onEditTime();
          else steps.edit(id);
        }}
      />
      {askedQuestion}
      {showsHours && (
        <div key="hours" className={swapClass}>
          {children}
        </div>
      )}
    </div>
  );
}
