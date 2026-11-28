import { describe, expect, it } from 'vitest';
import { assertBuildEnv } from './assertBuildEnv';

describe('assertBuildEnv', () => {
  it('accepts a build environment with an absolute VITE_APP_URL', () => {
    expect(() => {
      assertBuildEnv({ VITE_APP_URL: 'https://app.vibe.com.ar', VITE_SENTRY_DSN: 'https://key@o1.ingest.sentry.io/1' });
    }).not.toThrow();
  });

  it('fails the build when VITE_APP_URL is missing or blank', () => {
    expect(() => {
      assertBuildEnv({});
    }).toThrow(/VITE_APP_URL/);
    expect(() => {
      assertBuildEnv({ VITE_APP_URL: '   ', VITE_SENTRY_DSN: 'https://key@o1.ingest.sentry.io/1' });
    }).toThrow(/VITE_APP_URL/);
  });

  it('fails the build when VITE_APP_URL is not an absolute URL', () => {
    expect(() => {
      assertBuildEnv({ VITE_APP_URL: 'app.vibe.com.ar', VITE_SENTRY_DSN: 'https://key@o1.ingest.sentry.io/1' });
    }).toThrow(/absolute URL/);
  });

  // Without a DSN the bundle builds, deploys and runs with error reporting
  // silently off (`observability.ts` never loads the SDK): every production
  // error would go nowhere and nobody would know.
  it('fails the build when VITE_SENTRY_DSN is missing or blank', () => {
    expect(() => {
      assertBuildEnv({ VITE_APP_URL: 'https://app.vibe.com.ar' });
    }).toThrow(/VITE_SENTRY_DSN/);
    expect(() => {
      assertBuildEnv({ VITE_APP_URL: 'https://app.vibe.com.ar', VITE_SENTRY_DSN: ' ' });
    }).toThrow(/VITE_SENTRY_DSN/);
  });
});
