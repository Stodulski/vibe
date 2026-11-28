/**
 * Build-time gate for the variables a production bundle cannot run without.
 *
 * `import.meta.env` is substituted statically by `vite build`, so the schema
 * in `env.ts` (evaluated at module load) only ever runs in the browser: a
 * deploy that forgets a variable would build fine and then fail in every
 * user's tab. `vite.config.ts` calls this on a production-mode `vite build`
 * so the deploy fails instead (BLD-04). Dev, and the `--mode e2e` build the
 * e2e suite serves, are not gated; `env.ts` falls back to the page origin.
 *
 * `VITE_SENTRY_DSN` is optional to `env.ts` (dev, tests and the e2e build run
 * without it), but a production bundle without it builds, deploys and runs
 * with error reporting silently off: `observability.ts` never loads the SDK.
 * It is required only for a build that is deployed (`deploying`, true on
 * Vercel): CI's production build is checked and measured by Lighthouse, and a
 * DSN there would make the measured page load the SDK.
 */
const REQUIRED_BUILD_ENV = ['VITE_APP_URL'] as const;
const REQUIRED_DEPLOY_ENV = ['VITE_SENTRY_DSN'] as const;

export function assertBuildEnv(
  source: Record<string, string | undefined>,
  { deploying }: { deploying: boolean },
): void {
  const required = deploying ? [...REQUIRED_BUILD_ENV, ...REQUIRED_DEPLOY_ENV] : [...REQUIRED_BUILD_ENV];
  const missing = required.filter((name) => !source[name]?.trim());
  if (missing.length > 0) {
    throw new Error(
      `Missing required build environment variables: ${missing.join(', ')}. ` +
        'Set them in the deploy environment or a .env file (see .env.example).',
    );
  }
  for (const name of required) {
    if (!URL.canParse(source[name] ?? '')) {
      throw new Error(`${name} must be an absolute URL, got "${source[name] ?? ''}".`);
    }
  }
}
