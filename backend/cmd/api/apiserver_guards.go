// Package main: apiServerParamError and routeGuards are the two pieces
// routes.go's muxAdapter needs to register the generated ServerInterface
// through gen.HandlerWithOptions while keeping every route's guard chain and
// error-response shape exactly as its domain module's own Routes() method
// built them.
package main

import (
	"errors"
	"net/http"

	"github.com/stodulski/vibe-server/internal/httpx"
	gen "github.com/stodulski/vibe-server/internal/openapi/gen"
)

// guardKind is the base protection a route needs, before any idempotency
// replay. It mirrors the "owner"/"superAdmin"/"protected" combinators each
// domain's Routes() method used to build locally — one shared vocabulary
// instead of fourteen near-identical copies.
type guardKind int

const (
	// guardPublic carries no guard: the route is reachable without a
	// session, exactly as it was when it was registered with no wrapping at
	// all.
	guardPublic guardKind = iota
	// guardAuth is guards.RequireAuth alone.
	guardAuth
	// guardOwner is guards.RequireAuth(guards.RequireComplexOwner(next)).
	guardOwner
	// guardSuperAdmin is guards.RequireAuth(guards.RequireSuperAdmin(next)).
	guardSuperAdmin
)

// routeGuard is one route's protection: its base guard, plus, for the
// handful of write endpoints that replay Idempotency-Key, the scope its
// Routes() method passed to guards.Idempotent. Idempotency composes with the
// base guard rather than replacing it, and — as it did before this table —
// wraps on the inside, so the guard still runs first against an
// unauthenticated or cross-tenant caller.
type routeGuard struct {
	kind          guardKind
	idempotentKey string
}

// routeGuards maps every "METHOD /path" this application registers from
// internal/openapi/openapi.yaml (the same key shape as apiSurface in
// routes_surface_test.go and middleware.CrossTenantRoutes) to the guard
// chain its domain module used to build inline in its own Routes() method.
// muxAdapter.HandleFunc applies it, wrapped around the whole generated
// per-route dispatch function, when gen.HandlerWithOptions registers that
// route — see the comment there for why the guard must wrap parameter
// binding rather than run inside apiServer.
//
// TestRouteGuardsMatchesInventory (apiserver_test.go) asserts this map's key
// set is exactly apiSurface: every registered route has an entry, and no
// entry survives a route that was renamed or removed.
var routeGuards = map[string]routeGuard{
	"GET /.well-known/api-catalog":                                  {kind: guardPublic},
	"GET /api/sitemap.xml":                                          {kind: guardPublic},
	"POST /api/v1/auth/confirm-email-change":                        {kind: guardPublic},
	"POST /api/v1/auth/forgot-password":                             {kind: guardPublic},
	"POST /api/v1/auth/google/complete":                             {kind: guardPublic},
	"POST /api/v1/auth/google/finish":                               {kind: guardPublic},
	"GET /api/v1/auth/google/start":                                 {kind: guardPublic},
	"POST /api/v1/auth/login":                                       {kind: guardPublic},
	"POST /api/v1/auth/logout":                                      {kind: guardPublic},
	"DELETE /api/v1/auth/me":                                        {kind: guardAuth},
	"GET /api/v1/auth/me":                                           {kind: guardAuth},
	"PUT /api/v1/auth/me":                                           {kind: guardAuth},
	"POST /api/v1/auth/refresh":                                     {kind: guardPublic},
	"POST /api/v1/auth/register":                                    {kind: guardPublic},
	"POST /api/v1/auth/resend-verification":                         {kind: guardPublic},
	"POST /api/v1/auth/reset-password":                              {kind: guardPublic},
	"POST /api/v1/auth/verify-email":                                {kind: guardPublic},
	"POST /api/v1/book":                                             {kind: guardPublic, idempotentKey: "public-book"},
	"POST /api/v1/book/cancel":                                      {kind: guardPublic},
	"POST /api/v1/book/checkout/retry":                              {kind: guardPublic},
	"POST /api/v1/book/checkout/release":                            {kind: guardPublic},
	"POST /api/v1/book/holds":                                       {kind: guardPublic},
	"POST /api/v1/book/holds/{token}/release":                       {kind: guardPublic},
	"POST /api/v1/book/holds/{token}/leave":                         {kind: guardPublic},
	"POST /api/v1/book/holds/{token}/reclaim":                       {kind: guardPublic},
	"GET /api/v1/book/cancel-info":                                  {kind: guardPublic},
	"GET /api/v1/book/status":                                       {kind: guardPublic},
	"GET /api/v1/complexes":                                         {kind: guardAuth},
	"POST /api/v1/complexes":                                        {kind: guardAuth},
	"DELETE /api/v1/complexes/{id}":                                 {kind: guardOwner},
	"GET /api/v1/complexes/{id}":                                    {kind: guardOwner},
	"PUT /api/v1/complexes/{id}":                                    {kind: guardOwner},
	"GET /api/v1/complexes/{id}/audit-log":                          {kind: guardOwner},
	"GET /api/v1/complexes/{id}/blocked-slots":                      {kind: guardOwner},
	"DELETE /api/v1/complexes/{id}/blocked-slots/{slotID}":          {kind: guardOwner},
	"GET /api/v1/complexes/{id}/open-play-events":                   {kind: guardOwner},
	"POST /api/v1/complexes/{id}/open-play-events":                  {kind: guardOwner},
	"GET /api/v1/complexes/{id}/open-play-events/{eventID}":         {kind: guardOwner},
	"POST /api/v1/complexes/{id}/open-play-events/{eventID}/cancel": {kind: guardOwner},
	"POST /api/v1/complexes/{id}/open-play-events/{eventID}/registrations/{registrationID}/withdraw":                 {kind: guardOwner},
	"GET /api/v1/public/complexes/{slug}/events":                                                                     {kind: guardPublic},
	"GET /api/v1/public/complexes/{slug}/events/{eventID}":                                                           {kind: guardPublic},
	"POST /api/v1/public/complexes/{slug}/events/{eventID}/registrations":                                            {kind: guardPublic},
	"GET /api/v1/public/event-registrations/status":                                                                  {kind: guardPublic},
	"POST /api/v1/public/event-registrations/cancel":                                                                 {kind: guardPublic},
	"POST /api/v1/public/event-registrations/checkout":                                                               {kind: guardPublic},
	"GET /api/v1/complexes/{id}/tournaments":                                                                         {kind: guardOwner},
	"POST /api/v1/complexes/{id}/tournaments":                                                                        {kind: guardOwner},
	"GET /api/v1/complexes/{id}/tournaments/{tournamentID}":                                                          {kind: guardOwner},
	"POST /api/v1/complexes/{id}/tournaments/{tournamentID}/cancel":                                                  {kind: guardOwner},
	"POST /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/cancel":                          {kind: guardOwner},
	"POST /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/pairs/{registrationID}/withdraw": {kind: guardOwner},
	"POST /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/draw":                            {kind: guardOwner},
	"POST /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/draw/move":                       {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/schedule":                               {kind: guardOwner},
	"DELETE /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/schedule":                            {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/result":                                 {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/court-fee":                        {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/court-fee/{side}":                       {kind: guardOwner},
	"DELETE /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/court-fee/{side}":                    {kind: guardOwner},
	"GET /api/v1/public/complexes/{slug}/tournaments":                                                                {kind: guardPublic},
	"GET /api/v1/public/complexes/{slug}/tournaments/{tournamentID}":                                                 {kind: guardPublic},
	"POST /api/v1/public/complexes/{slug}/tournaments/{tournamentID}/categories/{categoryID}/pairs":                  {kind: guardPublic},
	"GET /api/v1/public/tournament-registrations/status":                                                             {kind: guardPublic},
	"POST /api/v1/public/tournament-registrations/cancel":                                                            {kind: guardPublic},
	"POST /api/v1/public/tournament-registrations/checkout":                                                          {kind: guardPublic},
	"GET /api/v1/complexes/{id}/bookings":                                                                            {kind: guardOwner},
	"POST /api/v1/complexes/{id}/bookings":                                                                           {kind: guardOwner, idempotentKey: "owner-book"},
	"POST /api/v1/complexes/{id}/booking-series":                                                                     {kind: guardOwner, idempotentKey: "owner-book-series"},
	"GET /api/v1/complexes/{id}/booking-series/{seriesID}":                                                           {kind: guardOwner},
	"POST /api/v1/complexes/{id}/booking-series/{seriesID}/skip":                                                     {kind: guardOwner},
	"POST /api/v1/complexes/{id}/booking-series/{seriesID}/end":                                                      {kind: guardOwner},
	"GET /api/v1/complexes/{id}/bookings/{bookingID}":                                                                {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/bookings/{bookingID}":                                                                {kind: guardOwner},
	"POST /api/v1/complexes/{id}/bookings/{bookingID}/cancel":                                                        {kind: guardOwner},
	"POST /api/v1/complexes/{id}/bookings/{bookingID}/confirm-payment":                                               {kind: guardOwner, idempotentKey: "confirm-payment"},
	"POST /api/v1/complexes/{id}/bookings/{bookingID}/attended":                                                      {kind: guardOwner},
	"POST /api/v1/complexes/{id}/bookings/{bookingID}/manual-refund":                                                 {kind: guardOwner, idempotentKey: "manual-refund"},
	"GET /api/v1/complexes/{id}/cash-session":                                                                        {kind: guardOwner},
	"GET /api/v1/complexes/{id}/cash-sessions":                                                                       {kind: guardOwner},
	"POST /api/v1/complexes/{id}/cash-sessions":                                                                      {kind: guardOwner, idempotentKey: "cashbox-open"},
	"GET /api/v1/complexes/{id}/cash-sessions/{sessionID}":                                                           {kind: guardOwner},
	"POST /api/v1/complexes/{id}/cash-sessions/{sessionID}/close":                                                    {kind: guardOwner, idempotentKey: "cashbox-close"},
	"POST /api/v1/complexes/{id}/cash-sessions/{sessionID}/movements":                                                {kind: guardOwner, idempotentKey: "cashbox-movement"},
	"POST /api/v1/complexes/{id}/cash-sessions/{sessionID}/movements/{movementID}/void":                              {kind: guardOwner, idempotentKey: "cashbox-void"},
	"GET /api/v1/complexes/{id}/clients":                                                                             {kind: guardOwner},
	"GET /api/v1/complexes/{id}/clients/{clientID}":                                                                  {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/clients/{clientID}":                                                                  {kind: guardOwner},
	"GET /api/v1/complexes/{id}/courts":                                                                              {kind: guardOwner},
	"POST /api/v1/complexes/{id}/courts":                                                                             {kind: guardOwner},
	"DELETE /api/v1/complexes/{id}/courts/{courtID}":                                                                 {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/courts/{courtID}":                                                                    {kind: guardOwner},
	"POST /api/v1/complexes/{id}/courts/{courtID}/block":                                                             {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/courts/{courtID}/prices":                                                             {kind: guardOwner},
	"GET /api/v1/complexes/{id}/events":                                                                              {kind: guardOwner},
	"DELETE /api/v1/complexes/{id}/mp/connect":                                                                       {kind: guardOwner},
	"GET /api/v1/complexes/{id}/products":                                                                            {kind: guardOwner},
	"POST /api/v1/complexes/{id}/products":                                                                           {kind: guardOwner, idempotentKey: "products-create"},
	"GET /api/v1/complexes/{id}/products/{productID}":                                                                {kind: guardOwner},
	"PATCH /api/v1/complexes/{id}/products/{productID}":                                                              {kind: guardOwner, idempotentKey: "products-update"},
	"POST /api/v1/complexes/{id}/products/{productID}/adjustments":                                                   {kind: guardOwner, idempotentKey: "products-adjust"},
	"POST /api/v1/complexes/{id}/products/{productID}/restock":                                                       {kind: guardOwner, idempotentKey: "products-restock"},
	"GET /api/v1/complexes/{id}/products/{productID}/stock-movements":                                                {kind: guardOwner},
	"GET /api/v1/complexes/{id}/sales":                                                                               {kind: guardOwner},
	"POST /api/v1/complexes/{id}/sales":                                                                              {kind: guardOwner, idempotentKey: "sales-create"},
	"GET /api/v1/complexes/{id}/cash/bookings-due":                                                                   {kind: guardOwner},
	"GET /api/v1/complexes/{id}/sales/{saleID}":                                                                      {kind: guardOwner},
	"POST /api/v1/complexes/{id}/sales/{saleID}/void":                                                                {kind: guardOwner, idempotentKey: "sales-void"},
	"POST /api/v1/complexes/{id}/mp/connect":                                                                         {kind: guardOwner},
	"POST /api/v1/complexes/{id}/mp/oauth-attempts":                                                                  {kind: guardOwner},
	"GET /api/v1/complexes/{id}/mp/status":                                                                           {kind: guardOwner},
	"GET /api/v1/complexes/{id}/instagram":                                                                           {kind: guardOwner},
	"DELETE /api/v1/complexes/{id}/instagram":                                                                        {kind: guardOwner},
	"POST /api/v1/complexes/{id}/instagram/connect":                                                                  {kind: guardOwner},
	"GET /api/v1/complexes/{id}/instagram/stories":                                                                   {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/instagram/stories":                                                                   {kind: guardOwner},
	"POST /api/v1/instagram/uninstall":                                                                               {kind: guardPublic},
	"POST /api/v1/instagram/delete":                                                                                  {kind: guardPublic},
	"GET /api/v1/instagram/callback":                                                                                 {kind: guardPublic},
	"GET /api/v1/complexes/{id}/reports/export":                                                                      {kind: guardOwner},
	"POST /api/v1/complexes/{id}/reports/exports":                                                                    {kind: guardOwner},
	"GET /api/v1/complexes/{id}/reports/exports/{exportID}":                                                          {kind: guardOwner},
	"GET /api/v1/complexes/{id}/reports/monthly":                                                                     {kind: guardOwner},
	"PUT /api/v1/complexes/{id}/schedules":                                                                           {kind: guardOwner},
	"GET /api/v1/complexes/{id}/stats":                                                                               {kind: guardOwner},
	"GET /api/v1/complexes/{id}/stats/clients":                                                                       {kind: guardOwner},
	"GET /api/v1/complexes/{id}/stats/occupancy":                                                                     {kind: guardOwner},
	"GET /api/v1/complexes/{id}/stats/revenue":                                                                       {kind: guardOwner},
	"DELETE /api/v1/complexes/{id}/uploads":                                                                          {kind: guardOwner},
	"POST /api/v1/complexes/{id}/uploads/presign":                                                                    {kind: guardOwner},
	"GET /api/v1/docs":                                     {kind: guardPublic},
	"GET /api/v1/healthcheck":                              {kind: guardPublic},
	"GET /api/v1/livez":                                    {kind: guardPublic},
	"GET /api/v1/openapi.json":                             {kind: guardPublic},
	"GET /api/v1/openapi.yaml":                             {kind: guardPublic},
	"GET /api/v1/places/autocomplete":                      {kind: guardAuth},
	"GET /api/v1/places/details":                           {kind: guardAuth},
	"GET /api/v1/public/complexes/{slug}":                  {kind: guardPublic},
	"GET /api/v1/public/complexes/{slug}/availability":     {kind: guardPublic},
	"GET /api/v1/public/complexes/{slug}/next-available":   {kind: guardPublic},
	"POST /api/v1/public/complexes/{slug}/waitlist":        {kind: guardPublic},
	"POST /api/v1/public/complexes/{slug}/waitlist/places": {kind: guardPublic},
	"PUT /api/v1/social/posts/{id}":                        {kind: guardPublic},
	"PUT /api/v1/social/posts/{id}/media/{name}":           {kind: guardPublic},
	"POST /api/v1/social/reconcile":                        {kind: guardPublic},
	"GET /api/v1/social/threads/connect":                   {kind: guardSuperAdmin},
	"GET /api/v1/social/threads/callback":                  {kind: guardPublic},
	"POST /api/v1/social/threads/uninstall":                {kind: guardPublic},
	"POST /api/v1/social/threads/delete":                   {kind: guardPublic},
	"POST /api/v1/public/email/unsubscribe":                {kind: guardPublic},
	"POST /api/v1/public/leads/abandoned-registration":     {kind: guardPublic},
	"GET /api/v1/public/hubs":                              {kind: guardPublic},
	"GET /api/v1/public/hubs/{city}/data":                  {kind: guardPublic},
	"GET /api/v1/sitemap.xml":                              {kind: guardPublic},
	"GET /api/v1/slug-available":                           {kind: guardAuth},
	"POST /api/v1/webhooks/mercadopago":                    {kind: guardPublic},
}

// guard applies g to next using the application's real guard implementations
// (auth, ownership, role, idempotency) — the same *middleware.Middleware
// methods httpx.Guards has always wrapped domain handlers with.
func guard(guards httpx.Guards, g routeGuard, next http.HandlerFunc) http.HandlerFunc {
	if g.idempotentKey != "" {
		next = guards.Idempotent(g.idempotentKey)(next)
	}
	switch g.kind {
	case guardPublic:
		// No guard: the route is reachable without a session.
	case guardAuth:
		next = guards.RequireAuth(next)
	case guardOwner:
		next = guards.RequireAuth(guards.RequireComplexOwner(next))
	case guardSuperAdmin:
		next = guards.RequireAuth(guards.RequireSuperAdmin(next))
	}
	return next
}

// apiServerParamError is gen.StdHTTPServerOptions.ErrorHandlerFunc. The
// generated wrapper's own path/query-parameter binding can reject a request
// (a malformed "id" that is not a UUID, a missing required query parameter)
// before any guard or handler runs.
//
// A required or malformed parameter is answered exactly like a handler's own
// field validation would: 422 with the field name, so a caller such as the
// public availability endpoint's "date" or blocked-slots' "date_from" gets
// the same {field, message} shape whichever layer caught it. Everything else
// oapi-codegen's binding can raise — too many values for a header, an
// unescaped cookie — is not attributable to one field, and answers the
// generic bad-request kind instead.
func (app *application) apiServerParamError(w http.ResponseWriter, r *http.Request, err error) {
	var required *gen.RequiredParamError
	if errors.As(err, &required) {
		app.respond.FailedValidation(w, r, map[string]string{required.ParamName: "must be provided"})
		return
	}

	var invalidFormat *gen.InvalidParamFormatError
	if errors.As(err, &invalidFormat) {
		app.respond.FailedValidation(w, r, map[string]string{invalidFormat.ParamName: invalidFormat.Err.Error()})
		return
	}

	var unmarshaling *gen.UnmarshalingParamError
	if errors.As(err, &unmarshaling) {
		app.respond.FailedValidation(w, r, map[string]string{unmarshaling.ParamName: unmarshaling.Err.Error()})
		return
	}

	app.respond.BadRequest(w, r, err)
}
