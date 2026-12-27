/**
 * The two @sentry/browser calls the storefront makes, as their own lazy chunk. Importing the
 * package namespace instead keeps every export (replay, feedback, tracing) and the chunk
 * grows several times over.
 */
export { captureException, init } from '@sentry/browser';
