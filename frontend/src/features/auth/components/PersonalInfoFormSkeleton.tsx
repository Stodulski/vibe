import { Skeleton } from '@/shared/components/ui/skeleton';
import {
  PERSONAL_INFO_FORM_CLASS,
  PERSONAL_INFO_NAMES_CLASS,
  PERSONAL_INFO_PHONE_CLASS,
} from './personal-info-form/personalInfoLayout';

/** One `FormField`: its 12px label, then the input. */
function FieldSkeleton({ className }: { className?: string }) {
  return (
    <div className="space-y-1.5">
      <Skeleton className="h-3 w-20 rounded-lg" />
      <div className={className}>
        <Skeleton className="h-10 w-full rounded-xl pointer-coarse:h-11" />
      </div>
    </div>
  );
}

/** Loading shape of `PersonalInfoForm`: names, email, phone, then the save footer. */
export function PersonalInfoFormSkeleton() {
  return (
    <div className={PERSONAL_INFO_FORM_CLASS}>
      <div className={PERSONAL_INFO_NAMES_CLASS}>
        <FieldSkeleton />
        <FieldSkeleton />
      </div>
      <FieldSkeleton />
      <FieldSkeleton className={PERSONAL_INFO_PHONE_CLASS} />
      <div className="border-border-subtle border-t pt-4">
        <Skeleton className="h-9 w-full rounded-full sm:w-24 pointer-coarse:h-11" />
      </div>
    </div>
  );
}
