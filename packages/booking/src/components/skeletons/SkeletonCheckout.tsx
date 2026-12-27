import { cn, messages, Skeleton } from '@vibe/ui';
import { BRAND_BAND_CLASS } from '../brandBand';
import { CHECKOUT_BACK_BOX_CLASS, CHECKOUT_BAND_STACK_CLASS, CHECKOUT_COLUMN_CLASS } from '../checkoutLayout';
import { TicketStub } from '../ticket/TicketParts';
import { INK_BLOCK } from './blocks';

/** `booking` is the confirm page; `signup` is an open play's or a tournament's checkout. */
type CheckoutVariant = 'booking' | 'signup';

/** `StepIndicator`: three circles, their labels from `sm:` up and the "Paso N de 3" line below them on a phone. */
function Steps() {
  return (
    <div className="flex flex-col items-center gap-1.5">
      <div className="flex items-center justify-center">
        {Array.from({ length: 3 }, (_, i) => (
          <div key={i} className="flex items-center">
            {i > 0 && <Skeleton className={cn('mx-2 h-px w-8 sm:w-12', INK_BLOCK)} />}
            <div className="flex items-center gap-2">
              <Skeleton className={cn('size-7 rounded-full', INK_BLOCK)} />
              <Skeleton className={cn('hidden h-4 w-14 sm:block', INK_BLOCK)} />
            </div>
          </div>
        ))}
      </div>
      <Skeleton className={cn('h-4 w-44 sm:hidden', INK_BLOCK)} />
    </div>
  );
}

/** One money row of the ticket, with the small note under it when it has one. */
function MoneyRow({ note = false }: { note?: boolean }) {
  return (
    <div>
      <Skeleton className={cn('h-5 w-full', INK_BLOCK)} />
      {note && <Skeleton className={cn('mt-1 h-4 w-3/4', INK_BLOCK)} />}
    </div>
  );
}

/** The ticket set bare in the band: what was chosen, the tear line, the money rows and the cancellation line. */
function Ticket({ variant }: { variant: CheckoutVariant }) {
  const booking = variant === 'booking';
  return (
    <div>
      <div className="space-y-6">
        <Skeleton className={cn('h-5 w-32', INK_BLOCK)} />
        <div>
          <Skeleton className={cn('h-5 w-44', INK_BLOCK)} />
          <Skeleton className={cn('h-9 w-52', INK_BLOCK)} />
        </div>
        <div>
          <Skeleton className={cn('h-6 w-40', INK_BLOCK)} />
          <div className="mt-2 flex gap-1.5">
            <Skeleton className={cn('h-5.5 w-16 rounded-full', INK_BLOCK)} />
            <Skeleton className={cn('h-5.5 w-20 rounded-full', INK_BLOCK)} />
          </div>
          {/* An open play's courts, or a category's match format. */}
          {!booking && (
            <>
              <Skeleton className={cn('mt-2 h-5 w-24', INK_BLOCK)} />
              <Skeleton className={cn('mt-1 h-5 w-48', INK_BLOCK)} />
            </>
          )}
        </div>
      </div>
      <TicketStub bare />
      <Skeleton className={cn('h-5 w-full', INK_BLOCK)} />
      <div className="mt-3 space-y-3">
        {/* A booking's deposit, then the service fee, the total band and what is left to pay at the venue. */}
        {booking && <MoneyRow />}
        <MoneyRow note />
        <Skeleton className={cn('h-14 w-full rounded-2xl sm:h-15', INK_BLOCK)} />
        {booking && (
          <div className="pt-3">
            <MoneyRow note />
          </div>
        )}
      </div>
      <Skeleton className={cn('mt-6 h-5 w-2/3', INK_BLOCK)} />
      {!booking && <Skeleton className={cn('h-5 w-1/3 sm:hidden', INK_BLOCK)} />}
    </div>
  );
}

/** One labelled `h-12` input, with the helper line under it when the real field has one. */
function Field({ help = false }: { help?: boolean }) {
  return (
    <div className="space-y-1.5">
      <Skeleton className="h-4 w-20" />
      <Skeleton className="h-12 w-full rounded-xl" />
      {help && <Skeleton className="h-3.5 w-40" />}
    </div>
  );
}

/** Name, phone and email, the booking's notes toggle, then the total, the pay button and the privacy lines. */
function Form({ variant }: { variant: CheckoutVariant }) {
  return (
    <div className="space-y-4">
      {variant === 'signup' && <Skeleton className="h-5 w-36" />}
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Field />
        <Field />
      </div>
      <Field help />
      <Field />
      {/* Who signs up: man or woman, two buttons side by side. */}
      {variant === 'signup' && (
        <div className="space-y-2">
          <Skeleton className="h-4 w-32" />
          <div className="grid grid-cols-2 gap-2">
            <Skeleton className="h-12 rounded-xl" />
            <Skeleton className="h-12 rounded-xl" />
          </div>
        </div>
      )}
      {variant === 'booking' && (
        <div className="flex min-h-11 items-center">
          <Skeleton className="h-4 w-28" />
        </div>
      )}
      <div className="space-y-2 pt-1">
        <Skeleton className="h-5 w-full" />
        <Skeleton className="h-14 w-full rounded-xl" />
      </div>
      <div>
        <Skeleton className="h-4 w-full" />
        <Skeleton className="mt-1 h-3 w-2/3" />
      </div>
    </div>
  );
}

/**
 * A checkout while it loads, in `CheckoutLayout`'s order: the green band with
 * the way back, the steps, a booking's hold countdown and the ticket, then the
 * form under it.
 */
export function SkeletonCheckout({ variant = 'booking' }: { variant?: CheckoutVariant }) {
  return (
    <div className={CHECKOUT_COLUMN_CLASS} role="status" aria-label={messages.loading}>
      <div className={cn(BRAND_BAND_CLASS, CHECKOUT_BAND_STACK_CLASS)}>
        <div className={cn(CHECKOUT_BACK_BOX_CLASS, 'pointer-coarse:min-h-11 pointer-coarse:sm:min-h-11')}>
          <Skeleton className={cn('h-5 w-36', INK_BLOCK)} />
        </div>
        <Steps />
        {variant === 'booking' && <Skeleton className={cn('mx-auto h-9 w-24', INK_BLOCK)} />}
        <Ticket variant={variant} />
      </div>
      <Form variant={variant} />
    </div>
  );
}
