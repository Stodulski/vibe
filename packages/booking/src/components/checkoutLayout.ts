/**
 * Layout shared by `CheckoutLayout` and `SkeletonCheckout`, so the skeleton
 * keeps the page's column and band when either changes.
 */

// gap, not space-y: the band resets its own margins at lg, which would swallow a space-y margin.
export const CHECKOUT_COLUMN_CLASS = 'flex w-full flex-col gap-6 sm:gap-8';

export const CHECKOUT_BAND_STACK_CLASS = 'space-y-6 sm:space-y-8';

/** The way back: a 48px touch target below `sm:`, a bare text line from `sm:` up. */
export const CHECKOUT_BACK_BOX_CLASS = 'flex min-h-12 items-center gap-1.5 text-sm sm:min-h-0';
