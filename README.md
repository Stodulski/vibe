# Vibe

Management and online bookings for sports complexes of every sport (pádel, fútbol, tenis, básquet, vóley, hockey, pickleball). One repository, three deployables:

| Package                 | Stack                   | Deploys to                 | Docs                         |
| ----------------------- | ----------------------- | -------------------------- | ---------------------------- |
| [`backend/`](backend)   | Go API, Postgres, Redis | Railway                    | [README](backend/README.md)  |
| [`frontend/`](frontend) | React, Vite, TypeScript | Vercel (`app.vibe.com.ar`) | [README](frontend/README.md) |
| [`landing/`](landing)   | Astro                   | Vercel (`vibe.com.ar`)     | scripts in `package.json`    |

Each package keeps its own toolchain, environment file and README. `frontend/` and `landing/` form one pnpm workspace rooted here, with one `pnpm-lock.yaml`: run `pnpm install` once from the repository root. There is no root build: work inside the package you are changing.

## CI

Workflows live in `.github/workflows/`. Their `push` triggers are filtered by path, so a push to `main`
that only touches one package runs only that package's checks. The ones that also run on
`pull_request` — `backend.yml`, `frontend.yml`, `packages.yml`, `e2e.yml` and `service-fee.yml` — do so without a path
filter: a required check that a paths filter skips never reports, and the pull request then waits for
it forever. (`landing-costos-mercadopago.yml` has no pull-request trigger at all; it is a daily cron.)

- `backend.yml` — lint, unit tests, build, vulnerability audit and integration tests for `backend/`.
- `frontend.yml` — typecheck, lint, format check and unit tests for `frontend/`.
- `packages.yml` — typecheck, lint and unit tests for the workspace packages in `packages/` (`@vibe/ui`, `@vibe/booking`), on any change to `packages/**`, the lockfile or the workspace file.
- `e2e.yml` — the client's Playwright suite against an isolated API, triggered by changes to either `backend/` or `frontend/`.
- `landing-costos-mercadopago.yml` — daily check that the MercadoPago fees published by the landing match the source.
- `service-fee.yml` — fails when the four places that state Vibe's own service fee (a flat amount per
  online payment) stop agreeing with `backend/internal/pricing/pricing.go`, which is what a client is
  actually charged. The fee is written in Go, in a client-side fallback, in the owner-facing copy and on
  the landing, and none of them can import another; the failure it prevents is the landing advertising a
  price the checkout does not charge. The landing terms import the landing constant, and the check also
  fails if they stop doing so or hard-code an amount. It has no paths filter on pull requests so it
  always reports, which is what lets it be made a required check.

## Deployment

Railway and Vercel each build one package, so every project is configured with its package directory as the root directory:

- Railway (`backend`): root directory `backend`, where the Dockerfile is read from. The service settings are Infrastructure as Code in `backend/.railway/railway.ts` (`railway config plan`, then `railway config apply`, from `backend/`).
- Vercel (`frontend`, `landing`): root directory set to the package; `vercel.json` in the landing applies from there.

The landing has server-rendered routes (`/canchas/[city]`), so its build uses the Vercel adapter and writes `.vercel/output`, which Vercel deploys instead of `dist/`. The `build:mirror` step therefore copies the generated sitemap, `llms.txt` and Markdown twins into `.vercel/output/static`. `PUBLIC_API_URL` is inlined at build time, so changing it needs a new deployment. `PUBLIC_TURNSTILE_SITE_KEY` (optional) is the Cloudflare Turnstile site key the storefront's confirm step shows; its widget must list `vibe.com.ar` among its hostnames, and the API only requires the token once `TURNSTILE_BOOKING_ENFORCE=true` is set on the backend.

All three projects watch this one repository, so before 2026-09-14 every push built every one of
them whatever it touched: a backend-only commit rebuilt two frontends, and a copy fix in the app
rebuilt the Go image and ran `preDeployCommand` against production Postgres. On Vercel that ran the
account into its daily deployment limit (`Deployment rate limited — retry in 24 hours`), which stops
production releases and not just previews. Each project now deploys only for its own directory:

| Project           | Where                  | Gate                              |
| ----------------- | ---------------------- | --------------------------------- |
| `vibe-frontend`   | `frontend/vercel.json` | `ignoreCommand`                   |
| `vibe-landing`    | `landing/vercel.json`  | `ignoreCommand`                   |
| backend (Railway) | `backend/.railway/railway.ts` | `watchPatterns: ["/backend/**"]` |

Each Vercel project is self-contained: its directory, plus the shared root workspace files
(`package.json`, `pnpm-workspace.yaml`, `pnpm-lock.yaml`) and `packages/`, which `frontend/` and
`landing/` install from. Its `ignoreCommand` diffs those paths too.

The Vercel gate compares against `VERCEL_GIT_PREVIOUS_SHA`, the commit last deployed for that
branch, so the diff spans the whole push; Vercel's own doc example uses `HEAD^ HEAD`, which sees only
the tip commit and would skip a build when the change sat in any earlier commit of the same push. It
is also written to stay inside the two exit codes Vercel documents — `0` skips, `1` builds — because
nothing is said about the rest and `git diff` against a SHA outside a shallow clone exits `128`. The
command resolves the SHA first and funnels every other outcome through an explicit `exit 1`, so only
a clean diff can return `0`: a build skipped by mistake ships nothing and reports nothing.

Railway's patterns are gitignore-style and resolve from the repository root even though the service's
root directory is `backend` — its documentation spells that out for a service rooted at `/app`, whose
pattern is still `/app/**`.

Vercel also builds **only `main`**: `git.deploymentEnabled` in each `vercel.json` maps `main` to
`true` and `**` to `false`. Two things about those patterns. They are minimatch, and `*` does not
cross a `/` — with `*` every `fix/…`, `ci/…` and Dependabot branch would have kept deploying, so it
has to be `**`. And overlapping rules deploy when at least one matching rule is `true`, which is why
`main` keeps its own explicit entry: if `**` ever behaved differently than expected the cost is extra
branch builds, never a `main` that silently stops shipping.

The cost is real and worth stating: **there are no preview deployments any more.** A pull request can
no longer be opened on a URL and clicked through before merge, so anything that only shows up in a
real deployment — a rewrite, a header, a CSP, a crawler path — is now verified on production after
the merge, or not at all.

Two caveats worth knowing before trusting a green PR:

- Vercel's checks are not among the required contexts on `main`, so a merge succeeds while production
  stays on the previous build. Verify a release by fetching a string the new build _removed_, never
  one it added — one it added may already have existed.
- The GitHub Actions workflows filter by path on `push` but not on `pull_request`, so every PR still
  runs the backend, frontend and E2E suites. Adding a `paths` filter there would leave the required
  checks permanently pending on a PR that does not touch them, which blocks the merge; the fix is to
  filter inside the jobs so the check still reports, and it has not been done.

## History

This repository was assembled on 2026-09-10 from the former `vibe-server`, `vibe-client` and `vibe-landing` repositories. Each package's history was rewritten under its directory and merged, so `git log -- <package>/` still reaches every original commit.
