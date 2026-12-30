export const queryKeys = {
  auth: {
    me: ['auth', 'me'] as const,
    logout: ['auth', 'logout'] as const,
    // The token is part of the key so the cache itself dedupes the (single-use)
    // verification call across StrictMode's double mount — see useVerifyEmail.
    verifyEmail: (token: string) => ['auth', 'verify-email', token] as const,
  },
  complexes: {
    all: ['complexes'] as const,
    detail: (id: string) => ['complexes', id] as const,
    bySlug: (slug: string) => ['complexes', 'slug', slug] as const,
    schedules: (id: string) => ['complexes', id, 'schedules'] as const,
    mpStatus: (id: string) => ['complexes', id, 'mp-status'] as const,
    instagramStatus: (id: string) => ['complexes', id, 'instagram-status'] as const,
    instagramStories: (id: string) => ['complexes', id, 'instagram-stories'] as const,
    slugAvailable: (slug: string) => ['complexes', 'slug-available', slug] as const,
  },
  courts: {
    byComplex: (complexId: string) => ['courts', complexId] as const,
    detail: (id: string) => ['courts', id] as const,
    blockedSlotsBase: (complexId: string) => ['courts', 'blockedSlots', complexId] as const,
    blockedSlots: (complexId: string, dateFrom: string, dateTo: string) =>
      ['courts', 'blockedSlots', complexId, dateFrom, dateTo] as const,
  },
  bookings: {
    all: ['bookings'] as const,
    byComplex: (complexId: string) => ['bookings', complexId] as const,
    // `date` is cut to its yyyy-MM-dd: `Booking.date` can arrive as a full
    // RFC 3339 timestamp (midnight UTC of the booking's calendar day, see the
    // OpenAPI note), and a caller passing it through would build a key no
    // calendar day reads. Its first ten characters ARE the day; converting the
    // instant to Argentina time would move it to the evening before.
    byDate: (complexId: string, date: string) => ['bookings', complexId, date.slice(0, 10)] as const,
    // 'detail' segment keeps this from colliding with `byComplex(id)`, which
    // shares the same `['bookings', <string>]` shape — without it,
    // invalidating one prefix-matches and clears the other's cache entries too.
    detail: (id: string) => ['bookings', 'detail', id] as const,
    // Every open detail, for a change that does not say which booking moved.
    detailBase: ['bookings', 'detail'] as const,
    // Same reasoning as 'detail': the literal segment keeps it off `byDate`'s shape.
    series: (complexId: string, seriesId: string) => ['bookings', 'series', complexId, seriesId] as const,
    // Every `series` entry of the complex, for a write on one booking that
    // does not know which series (if any) it belongs to.
    seriesBase: (complexId: string) => ['bookings', 'series', complexId] as const,
  },
  // Open-play events ("canchas abiertas"). The literal segment after the complex
  // keeps list and detail keys off each other's shape, so invalidating the
  // lists never clears a detail entry by prefix and vice versa.
  events: {
    base: (complexId: string) => ['events', complexId] as const,
    list: (complexId: string, dateFrom: string, dateTo: string) =>
      ['events', complexId, 'list', dateFrom, dateTo] as const,
    detail: (complexId: string, eventId: string) => ['events', complexId, 'detail', eventId] as const,
  },
  // Tournaments: same shape as events, so invalidating the lists never clears a detail by prefix.
  tournaments: {
    base: (complexId: string) => ['tournaments', complexId] as const,
    list: (complexId: string, dateFrom: string, dateTo: string) =>
      ['tournaments', complexId, 'list', dateFrom, dateTo] as const,
    detail: (complexId: string, tournamentId: string) => ['tournaments', complexId, 'detail', tournamentId] as const,
  },
  clients: {
    byComplex: (complexId: string) => ['clients', complexId] as const,
    // The list's key is `byComplex` plus its search text, so without the 'detail'
    // segment an empty search and no selected client share one cache entry.
    detail: (complexId: string, clientId: string) => ['clients', complexId, 'detail', clientId] as const,
  },
  // A note whose save failed, kept so coming back to the client offers it again.
  // Its own root: nothing that refreshes clients should touch it.
  unsavedClientNote: (complexId: string, clientId: string) => ['unsavedClientNote', complexId, clientId] as const,
  mpFees: {
    // Not complex-scoped: one shared static file on the landing, matched
    // against a province client-side.
    costs: ['mpFees', 'costs'] as const,
  },
  // Not booking-scoped by id: the cancellation link carries an opaque token and
  // the booking it resolves to is exactly what this query answers.
  cancelInfo: {
    byToken: (token: string) => ['cancel-info', token] as const,
  },
  bookingStatus: {
    byId: (id: string) => ['bookingStatus', id] as const,
  },
  dashboard: {
    stats: (complexId: string) => ['dashboard', 'stats', complexId] as const,
    revenue: (complexId: string, period: string) => ['dashboard', 'revenue', complexId, period] as const,
    occupancy: (complexId: string) => ['dashboard', 'occupancy', complexId] as const,
    clients: (complexId: string) => ['dashboard', 'clients', complexId] as const,
  },
  // JOB-06's async export: one entry per job id, so a stale poll for a
  // previous export can never satisfy a new one started right after it.
  reportsExport: {
    status: (complexId: string, exportId: string) => ['reportsExport', complexId, exportId] as const,
  },
  cash: {
    // The currently open session (or 404) — its own key, not nested under
    // `sessions`, because it is invalidated by every write (open/close/
    // movement/void) while the history list only changes on open/close.
    current: (complexId: string) => ['cash', 'current', complexId] as const,
    sessions: (complexId: string) => ['cash', 'sessions', complexId] as const,
    detail: (complexId: string, sessionId: string) => ['cash', 'detail', complexId, sessionId] as const,
    // Matches every `detail` entry for the complex regardless of session id —
    // for a write that affects the currently open session's ledger (a
    // restock's cash expense) without knowing that session's id at the call
    // site (`features/products`' `useRestockProduct`, which never fetches it).
    detailBase: (complexId: string) => ['cash', 'detail', complexId] as const,
    // Today's bookings that still owe money, for the sell page. Its own key
    // (not under `detail`), so a sale's ledger invalidation never refetches it
    // by accident, and the sale itself invalidates it explicitly.
    bookingsDue: (complexId: string) => ['cash', 'bookings-due', complexId] as const,
  },
  products: {
    // Split by `active` so switching the Activos/Inactivos filter never
    // serves the other bucket's cached list, and both stay independently
    // cacheable.
    byComplex: (complexId: string, active?: boolean) => ['products', complexId, active] as const,
    // Matches every `byComplex` entry regardless of `active`, for
    // invalidating the whole catalog after a write.
    byComplexAll: (complexId: string) => ['products', complexId] as const,
    detail: (complexId: string, productId: string) => ['products', 'detail', complexId, productId] as const,
    stockMovements: (complexId: string, productId: string) =>
      ['products', 'stock-movements', complexId, productId] as const,
  },
  sales: {
    // Always scoped to one session — the "Vender" screen only ever shows the
    // currently open session's own sales (`odd/tasks/pos-cashbox.md` T5b), so
    // there is no unscoped `byComplex` entry to invalidate alongside this one.
    bySession: (complexId: string, sessionId: string) => ['sales', complexId, sessionId] as const,
  },
};
