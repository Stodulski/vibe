import { describe, expect, it } from 'vitest';
import { assertBuildEnv } from './assertBuildEnv';

describe('assertBuildEnv', () => {
  it('accepts a build environment with an absolute VITE_APP_URL', () => {
    expect(() => {
      assertBuildEnv(
        { VITE_APP_URL: 'https://app.vibe.com.ar', VITE_SENTRY_DSN: 'https://key@o1.ingest.sentry.io/1' },
        { deploying: true },
      );
    }).not.toThrow();
  });

  it('fails the build when VITE_APP_URL is missing or blank', () => {
    expect(() => {
      assertBuildEnv({}, { deploying: true });
    }).toThrow(/VITE_APP_URL/);
    expect(() => {
      assertBuildEnv(
        { VITE_APP_URL: '   ', VITE_SENTRY_DSN: 'https://key@o1.ingest.sentry.io/1' },
        { deploying: true },
      );
    }).toThrow(/VITE_APP_URL/);
  });

  it('fails the build when VITE_APP_URL is not an absolute URL', () => {
    expect(() => {
      assertBuildEnv(
        { VITE_APP_URL: 'app.vibe.com.ar', VITE_SENTRY_DSN: 'https://key@o1.ingest.sentry.io/1' },
        { deploying: true },
      );
    }).toThrow(/absolute URL/);
  });

  // Without a DSN the bundle builds, deploys and runs with error reporting
  // silently off (`observability.ts` never loads the SDK): every production
  // error would go nowhere and nobody would know.
  it('fails the build when VITE_SENTRY_DSN is missing or blank', () => {
    expect(() => {
      assertBuildEnv({ VITE_APP_URL: 'https://app.vibe.com.ar' }, { deploying: true });
    }).toThrow(/VITE_SENTRY_DSN/);
    expect(() => {
      assertBuildEnv({ VITE_APP_URL: 'https://app.vibe.com.ar', VITE_SENTRY_DSN: ' ' }, { deploying: true });
    }).toThrow(/VITE_SENTRY_DSN/);
  });

  // CI's production build is checked and measured by Lighthouse, never
  // deployed. A placeholder DSN there made the measured page load the Sentry
  // SDK, which the score was never calibrated for.
  it('does not require VITE_SENTRY_DSN for a build that is not deployed', () => {
    expect(() => {
      assertBuildEnv({ VITE_APP_URL: 'https://app.vibe.com.ar' }, { deploying: false });
    }).not.toThrow();
  });
});
