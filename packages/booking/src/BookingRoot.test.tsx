import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { renderToStaticMarkup } from 'react-dom/server';
import { BookingRoot } from './BookingRoot';
import type { BookingConfig } from './config';
import { createBookingQueryClient } from './lib/bookingQueryClient';

const BASE_CONFIG: BookingConfig = {
  apiBaseUrl: 'http://localhost/api/v1',
  publicSiteUrl: 'http://localhost',
  privacyUrl: 'https://vibe.com.ar/privacidad',
};

function Exploding(): never {
  throw new Error('render failed');
}

function silenceReactErrorLog() {
  // React logs every caught render error; the test throws one on purpose.
  return vi.spyOn(console, 'error').mockImplementation(() => undefined);
}

describe('BookingRoot error boundary', () => {
  it('reports a render error of the page to the host and shows a fallback instead of a blank island', () => {
    silenceReactErrorLog();
    const reportError = vi.fn();

    render(
      <BookingRoot config={{ ...BASE_CONFIG, reportError }} toaster={false} queryClient={createBookingQueryClient()}>
        <Exploding />
      </BookingRoot>,
    );

    expect(reportError).toHaveBeenCalledTimes(1);
    const [error, context] = reportError.mock.calls[0] as [unknown, Record<string, unknown>];
    expect(error).toBeInstanceOf(Error);
    expect((error as Error).message).toBe('render failed');
    expect(context).toMatchObject({ boundary: 'booking-root' });
    expect(typeof context.componentStack).toBe('string');
    expect(screen.getByRole('alert')).toBeInTheDocument();
  });

  it('still shows the fallback when the host passes no reporter', () => {
    silenceReactErrorLog();

    render(
      <BookingRoot config={BASE_CONFIG} toaster={false} queryClient={createBookingQueryClient()}>
        <Exploding />
      </BookingRoot>,
    );

    expect(screen.getByRole('alert')).toBeInTheDocument();
  });

  it('adds no markup of its own, so the server render and the hydrated island match', () => {
    const markup = renderToStaticMarkup(
      <BookingRoot config={BASE_CONFIG} toaster={false} queryClient={createBookingQueryClient()}>
        <p>page</p>
      </BookingRoot>,
    );

    expect(markup).toBe('<p>page</p>');
  });
});
