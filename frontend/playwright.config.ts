import { defineConfig, devices } from '@playwright/test';

const CI = !!process.env.CI;

// Defaults preserve today's behaviour (dev Vite on :5173) when unset. `make
// e2e` in backend sets these to an isolated port (:5174) and an
// isolated-backend web-server command, so a local `pnpm test:e2e` never
// touches the developer's running dev Vite/API by accident.
const BASE_URL = process.env.PLAYWRIGHT_BASE_URL ?? 'http://localhost:5173';
const WEB_SERVER_COMMAND = process.env.PLAYWRIGHT_WEB_SERVER_COMMAND ?? 'pnpm exec vite --mode e2e';

// The public pages (/c/<slug>, booking, cancel) are served by landing/, on its
// own origin. `make e2e` picks the port and points PUBLIC_API_URL at the
// isolated API; the landing dev server is started next to the app and reads
// that URL at runtime.
const LANDING_URL = process.env.PLAYWRIGHT_LANDING_URL ?? 'http://localhost:4322';
const LANDING_API_URL = process.env.PLAYWRIGHT_LANDING_API_URL ?? 'http://localhost:8080/api/v1';
const LANDING_PORT = new URL(LANDING_URL).port || '4322';

export default defineConfig({
  testDir: './e2e/specs',
  fullyParallel: true,
  forbidOnly: CI,
  retries: CI ? 1 : 0,
  workers: CI ? 1 : undefined,
  reporter: CI ? 'html' : 'list',
  outputDir: './e2e-results',

  use: {
    baseURL: BASE_URL,
    locale: 'es-AR',
    timezoneId: 'America/Argentina/Buenos_Aires',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },

  globalSetup: './e2e/setup/global.setup.ts',

  // In this order on purpose: tests start in project order, so the slow serial
  // ones go first and the short ones fill the other worker. The CI shards cut
  // the same order (PWTEST_SHARD_WEIGHTS in .github/workflows/e2e.yml).
  projects: [
    {
      name: 'setup',
      testDir: './e2e/setup',
      testMatch: 'auth.setup.ts',
    },
    {
      // Every spec that opens or closes the shared complex's cash till. There
      // is one till per complex and these all use the same complex, so two of
      // them running at once close each other's session mid-test (seen in CI,
      // where the suite runs on 2 workers). One worker here keeps them in
      // sequence among themselves while the rest of the suite stays parallel.
      name: 'till',
      use: {
        ...devices['Desktop Chrome'],
      },
      dependencies: ['setup'],
      workers: 1,
      testMatch: ['cash.spec.ts', 'cash-flows.spec.ts', 'manual-refund.spec.ts', 'products.spec.ts', 'sell.spec.ts'],
    },
    {
      name: 'authenticated',
      use: {
        ...devices['Desktop Chrome'],
      },
      dependencies: ['setup'],
      testMatch: [
        'owner-booking.spec.ts',
        'owner-booking-create.spec.ts',
        'cancel-booking.spec.ts',
        'authorization.spec.ts',
        'tenant-isolation.spec.ts',
        'court-management.spec.ts',
        'dashboard.spec.ts',
        'clients.spec.ts',
        'settings.spec.ts',
        'navigation.spec.ts',
        'profile.spec.ts',
        'reports.spec.ts',
        'confirm-payment.spec.ts',
        'blocked-slots.spec.ts',
        'public-cancel-link.spec.ts',
        'deposit-booking.spec.ts',
        'court-prices.spec.ts',
        'booking-attendance.spec.ts',
        // Four owner specs that were in no project and therefore never ran.
        'blocked-slots-availability.spec.ts',
        'clients-search.spec.ts',
        'court-management-display.spec.ts',
        'settings-tabs.spec.ts',
        // Mixes authenticatedPage (dashboard/bookings/settings) and a plain,
        // unauthenticated page (login) in one file — belongs here for the
        // former; nothing about the latter requires the 'public' project.
        'a11y.spec.ts',
      ],
    },
    {
      // Pay through the fake Mercado Pago (e2e/mp-fake) on complexes of their
      // own (helpers/events-fixtures.ts provisionWorld), so they need neither
      // the shared login nor the single-worker storefront project.
      name: 'payments',
      use: { ...devices['Desktop Chrome'] },
      testMatch: [
        'mp-storefront-payments.spec.ts',
        // Its own seller at the fake, whose tokens it expires: what the fake
        // does like Mercado Pago (credentials, expiry, refund webhooks) and
        // what the backend does with it.
        'mp-fake-fidelity.spec.ts',
      ],
    },
    {
      // Storefront specs that pick a slot. Picking a court takes a 15-minute
      // hold that occupies the slot at once, and they all book the first free
      // slot of the same public complex, so two running at once take the same
      // slot and one gets 409. One worker keeps them in sequence; a later one
      // sees the earlier hold as taken and picks the next slot.
      name: 'storefront',
      use: { ...devices['Desktop Chrome'] },
      workers: 1,
      testMatch: [
        'public-booking-form.spec.ts',
        'public-booking.spec.ts',
        'public-booking-keyboard.spec.ts',
        'mp-fake-smoke.spec.ts',
      ],
    },
    {
      name: 'public',
      use: { ...devices['Desktop Chrome'] },
      testMatch: [
        'auth.spec.ts',
        'auth-validation.spec.ts',
        // Two unauthenticated specs that were in no project and never ran.
        'auth-navigation.spec.ts',
        // Public pages on the landing (see e2e/helpers/landing.ts). They use
        // no login, so they share the unauthenticated project. The ones that
        // pick a slot run in 'storefront' above.
        'public-cancel.spec.ts',
        'onboarding.spec.ts',
        // Registers and logs in its own dedicated, disposable owner account
        // rather than depending on `setup` — deliberately forces a token
        // refresh, which rotates that account's refresh token, so it must
        // never share a session with any other spec (see the spec's own
        // top-of-file comment).
        'token-refresh.spec.ts',
        // No login at all — a fresh, unauthenticated page/context is exactly
        // what its offline and service-worker-update checks need.
        'pwa.spec.ts',
      ],
    },
  ],

  webServer: [
    {
      command: WEB_SERVER_COMMAND,
      url: BASE_URL,
      reuseExistingServer: !CI,
      // `make e2e` builds the app before serving it (see backend/scripts/e2e-run.sh):
      // the default dev server needs seconds, the production build needs a minute.
      timeout: 180_000,
    },
    {
      // Astro dev, not a build: the complex page is SSR, so it reads
      // PUBLIC_API_URL per request and needs no rebuild per API port.
      command: `pnpm --dir ../landing exec astro dev --host localhost --port ${LANDING_PORT} --strictPort`,
      url: LANDING_URL,
      reuseExistingServer: !CI,
      // Astro 7 detaches `astro dev` (prints its URL and exits 0) when it
      // detects an AI agent shell, which Playwright reads as an early exit.
      // ASTRO_DEV_BACKGROUND turns that detection off so the server stays
      // in the foreground.
      // PUBLIC_TURNSTILE_SITE_KEY is Cloudflare's always-pass test site key, the
      // landing's twin of the app's VITE_TURNSTILE_SITE_KEY in e2e-run.sh: the
      // confirm step renders the widget and sends a token the backend's test
      // secret accepts.
      env: {
        PUBLIC_API_URL: LANDING_API_URL,
        ASTRO_DEV_BACKGROUND: '0',
        PUBLIC_TURNSTILE_SITE_KEY: '1x00000000000000000000AA',
      },
      timeout: 180_000,
    },
  ],
});
