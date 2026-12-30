// apiServer implements gen.ServerInterface, generated from
// internal/openapi/openapi.yaml by oapi-codegen (see internal/openapi/gen).
// Every method below does exactly what the operation's entry in its domain
// module's Routes() method did before this file replaced it as the
// production registration path: call the existing handler, unchanged. Most
// domains' Routes() method is gone now that nothing calls it; audit.Handler
// and openapi.Handler keep theirs because their own package tests still
// exercise it directly. The generated path/query parameters are intentionally
// unused —
// the handlers already read them, through httpx.ReadUUIDParam, r.PathValue
// and the query-string helpers — because using them here would mean
// duplicating that parsing for no behavioural change.
//
// The guard chain (auth, ownership, role, idempotency) that used to be built
// inline in each Routes() method is NOT applied here. It is applied one
// level out, in muxAdapter.HandleFunc (routes.go), around the whole
// generated per-route dispatch function — parameter binding included —
// because oapi-codegen's std-http-server parses required parameters before
// calling into ServerInterface, and an unauthenticated or cross-tenant
// caller must still be rejected before any parameter parsing runs, exactly
// as it was when the domain handler did both jobs.
package main

import (
	"net/http"

	"github.com/stodulski/vibe-server/internal/complexes"
	gen "github.com/stodulski/vibe-server/internal/openapi/gen"
	"github.com/stodulski/vibe-server/internal/social"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

// apiServer is the ServerInterface implementation; app is the whole
// composition root because handlers span every domain.
type apiServer struct {
	app *application
}

func newAPIServer(app *application) *apiServer { return &apiServer{app: app} }

// var _ gen.ServerInterface = (*apiServer)(nil) is the compile-time half of
// the design's proof: a paths entry the document adds with no method here
// fails the build, and every method below must therefore stay one-to-one
// with the document's operations.
var _ gen.ServerInterface = (*apiServer)(nil)

// PublicsiteSitemapMoved implements gen.ServerInterface for publicsiteSitemapMoved
// (GET /api/sitemap.xml). Guarded by routeGuards; see the type comment above.
func (s *apiServer) PublicsiteSitemapMoved(w http.ResponseWriter, r *http.Request) {
	s.app.publicsite.SitemapMoved(w, r)
}

// AuthForgotPassword implements gen.ServerInterface for authForgotPassword
// (POST /api/v1/auth/forgot-password). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthForgotPassword(w http.ResponseWriter, r *http.Request) {
	s.app.auth.ForgotPassword(w, r)
}

// AuthGoogleComplete implements gen.ServerInterface for authGoogleComplete
// (POST /api/v1/auth/google/complete). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthGoogleComplete(w http.ResponseWriter, r *http.Request) {
	s.app.auth.GoogleComplete(w, r)
}

// AuthGoogleStart implements gen.ServerInterface for authGoogleStart
// (GET /api/v1/auth/google/start). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthGoogleStart(w http.ResponseWriter, r *http.Request) {
	s.app.auth.GoogleStart(w, r)
}

// AuthGoogleFinish implements gen.ServerInterface for authGoogleFinish
// (POST /api/v1/auth/google/finish). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthGoogleFinish(w http.ResponseWriter, r *http.Request) {
	s.app.auth.GoogleFinish(w, r)
}

// AuthLogin implements gen.ServerInterface for authLogin
// (POST /api/v1/auth/login). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthLogin(w http.ResponseWriter, r *http.Request) {
	s.app.auth.Login(w, r)
}

// AuthLogout implements gen.ServerInterface for authLogout
// (POST /api/v1/auth/logout). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthLogout(w http.ResponseWriter, r *http.Request) {
	s.app.auth.Logout(w, r)
}

// AuthConfirmEmailChange implements gen.ServerInterface for authConfirmEmailChange
// (POST /api/v1/auth/confirm-email-change). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthConfirmEmailChange(w http.ResponseWriter, r *http.Request) {
	s.app.auth.ConfirmEmailChange(w, r)
}

// AuthDeleteAccount implements gen.ServerInterface for authDeleteAccount
// (DELETE /api/v1/auth/me). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthDeleteAccount(w http.ResponseWriter, r *http.Request) {
	s.app.auth.DeleteAccount(w, r)
}

// AuthGetCurrentUser implements gen.ServerInterface for authGetCurrentUser
// (GET /api/v1/auth/me). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthGetCurrentUser(w http.ResponseWriter, r *http.Request) {
	s.app.auth.CurrentUser(w, r)
}

// AuthUpdateCurrentUser implements gen.ServerInterface for authUpdateCurrentUser
// (PUT /api/v1/auth/me). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthUpdateCurrentUser(w http.ResponseWriter, r *http.Request) {
	s.app.auth.UpdateCurrentUser(w, r)
}

// AuthRefresh implements gen.ServerInterface for authRefresh
// (POST /api/v1/auth/refresh). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthRefresh(w http.ResponseWriter, r *http.Request) {
	s.app.auth.Refresh(w, r)
}

// AuthRegister implements gen.ServerInterface for authRegister
// (POST /api/v1/auth/register). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthRegister(w http.ResponseWriter, r *http.Request) {
	s.app.auth.Register(w, r)
}

// AuthResendVerification implements gen.ServerInterface for authResendVerification
// (POST /api/v1/auth/resend-verification). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthResendVerification(w http.ResponseWriter, r *http.Request) {
	s.app.auth.ResendVerification(w, r)
}

// AuthResetPassword implements gen.ServerInterface for authResetPassword
// (POST /api/v1/auth/reset-password). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthResetPassword(w http.ResponseWriter, r *http.Request) {
	s.app.auth.ResetPassword(w, r)
}

// AuthVerifyEmail implements gen.ServerInterface for authVerifyEmail
// (POST /api/v1/auth/verify-email). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuthVerifyEmail(w http.ResponseWriter, r *http.Request) {
	s.app.auth.VerifyEmail(w, r)
}

// BookingsPublicCreate implements gen.ServerInterface for bookingsPublicCreate
// (POST /api/v1/book). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicCreate(w http.ResponseWriter, r *http.Request, params gen.BookingsPublicCreateParams) {
	s.app.bookings.PublicBook(w, r)
}

// BookingsPublicHoldCreate implements gen.ServerInterface for bookingsPublicHoldCreate
// (POST /api/v1/book/holds). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicHoldCreate(w http.ResponseWriter, r *http.Request) {
	s.app.bookings.TakeHold(w, r)
}

// BookingsPublicHoldRelease implements gen.ServerInterface for bookingsPublicHoldRelease
// (POST /api/v1/book/holds/{token}/release). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicHoldRelease(w http.ResponseWriter, r *http.Request, token string) {
	s.app.bookings.ReleaseHold(w, r, token)
}

// BookingsPublicHoldLeave implements gen.ServerInterface for bookingsPublicHoldLeave
// (POST /api/v1/book/holds/{token}/leave). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicHoldLeave(w http.ResponseWriter, r *http.Request, token string) {
	s.app.bookings.LeaveHold(w, r, token)
}

// BookingsPublicHoldReclaim implements gen.ServerInterface for bookingsPublicHoldReclaim
// (POST /api/v1/book/holds/{token}/reclaim). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicHoldReclaim(w http.ResponseWriter, r *http.Request, token string) {
	s.app.bookings.ReclaimHold(w, r, token)
}

// BookingsPublicCheckoutRetry implements gen.ServerInterface for bookingsPublicCheckoutRetry
// (POST /api/v1/book/checkout/retry). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicCheckoutRetry(w http.ResponseWriter, r *http.Request) {
	s.app.bookings.RetryCheckout(w, r)
}

// BookingsPublicCheckoutRelease implements gen.ServerInterface for bookingsPublicCheckoutRelease
// (POST /api/v1/book/checkout/release). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicCheckoutRelease(w http.ResponseWriter, r *http.Request) {
	s.app.bookings.ReleaseCheckout(w, r)
}

// BookingsPublicCancel implements gen.ServerInterface for bookingsPublicCancel
// (POST /api/v1/book/cancel). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicCancel(w http.ResponseWriter, r *http.Request) {
	s.app.bookings.PublicCancel(w, r)
}

// BookingsPublicCancelInfo implements gen.ServerInterface for bookingsPublicCancelInfo
// (GET /api/v1/book/cancel-info). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicCancelInfo(w http.ResponseWriter, r *http.Request, params gen.BookingsPublicCancelInfoParams) {
	s.app.bookings.PublicCancelInfo(w, r)
}

// BookingsPublicStatus implements gen.ServerInterface for bookingsPublicStatus
// (GET /api/v1/book/status). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsPublicStatus(w http.ResponseWriter, r *http.Request, params gen.BookingsPublicStatusParams) {
	s.app.bookings.PublicStatus(w, r)
}

// ComplexesList implements gen.ServerInterface for complexesList
// (GET /api/v1/complexes). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesList(w http.ResponseWriter, r *http.Request) {
	s.app.complexes.List(w, r)
}

// ComplexesCreate implements gen.ServerInterface for complexesCreate
// (POST /api/v1/complexes). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesCreate(w http.ResponseWriter, r *http.Request) {
	s.app.complexes.Create(w, r)
}

// ComplexesDelete implements gen.ServerInterface for complexesDelete
// (DELETE /api/v1/complexes/{id}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesDelete(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.complexes.Delete(w, r)
}

// ComplexesGet implements gen.ServerInterface for complexesGet
// (GET /api/v1/complexes/{id}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesGet(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.complexes.Get(w, r)
}

// ComplexesUpdate implements gen.ServerInterface for complexesUpdate
// (PUT /api/v1/complexes/{id}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesUpdate(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.ComplexesUpdateParams) {
	s.app.complexes.Update(w, r)
}

// AuditListComplexLog implements gen.ServerInterface for auditListComplexLog
// (GET /api/v1/complexes/{id}/audit-log). Guarded by routeGuards; see the type comment above.
func (s *apiServer) AuditListComplexLog(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.AuditListComplexLogParams) {
	s.app.auditTrail.List(w, r)
}

// CourtsListBlockedSlots implements gen.ServerInterface for courtsListBlockedSlots
// (GET /api/v1/complexes/{id}/blocked-slots). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsListBlockedSlots(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.CourtsListBlockedSlotsParams) {
	s.app.courts.ListBlockedSlots(w, r)
}

// CourtsDeleteBlockedSlot implements gen.ServerInterface for courtsDeleteBlockedSlot
// (DELETE /api/v1/complexes/{id}/blocked-slots/{slotID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsDeleteBlockedSlot(w http.ResponseWriter, r *http.Request, id gen.PathID, slotID openapi_types.UUID) {
	s.app.courts.DeleteBlockedSlot(w, r)
}

// BookingsList implements gen.ServerInterface for bookingsList
// (GET /api/v1/complexes/{id}/bookings). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsList(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.BookingsListParams) {
	s.app.bookings.List(w, r)
}

// BookingsCreate implements gen.ServerInterface for bookingsCreate
// (POST /api/v1/complexes/{id}/bookings). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsCreate(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.BookingsCreateParams) {
	s.app.bookings.Create(w, r)
}

// BookingSeriesCreate implements gen.ServerInterface for bookingSeriesCreate
// (POST /api/v1/complexes/{id}/booking-series). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingSeriesCreate(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.BookingSeriesCreateParams) {
	s.app.bookings.CreateSeries(w, r)
}

// BookingSeriesGet implements gen.ServerInterface for bookingSeriesGet
// (GET /api/v1/complexes/{id}/booking-series/{seriesID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingSeriesGet(w http.ResponseWriter, r *http.Request, id gen.PathID, seriesID gen.SeriesID) {
	s.app.bookings.GetSeries(w, r)
}

// BookingSeriesSkip implements gen.ServerInterface for bookingSeriesSkip
// (POST /api/v1/complexes/{id}/booking-series/{seriesID}/skip). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingSeriesSkip(w http.ResponseWriter, r *http.Request, id gen.PathID, seriesID gen.SeriesID) {
	s.app.bookings.SkipSeriesDate(w, r)
}

// BookingSeriesEnd implements gen.ServerInterface for bookingSeriesEnd
// (POST /api/v1/complexes/{id}/booking-series/{seriesID}/end). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingSeriesEnd(w http.ResponseWriter, r *http.Request, id gen.PathID, seriesID gen.SeriesID) {
	s.app.bookings.EndSeries(w, r)
}

// EventsList implements gen.ServerInterface for eventsList
// (GET /api/v1/complexes/{id}/open-play-events). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsList(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.EventsListParams) {
	s.app.openPlay.List(w, r)
}

// EventsCreate implements gen.ServerInterface for eventsCreate
// (POST /api/v1/complexes/{id}/open-play-events). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsCreate(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.openPlay.Create(w, r)
}

// EventsGet implements gen.ServerInterface for eventsGet
// (GET /api/v1/complexes/{id}/open-play-events/{eventID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsGet(w http.ResponseWriter, r *http.Request, id gen.PathID, eventID gen.EventID) {
	s.app.openPlay.Get(w, r)
}

// EventsCancel implements gen.ServerInterface for eventsCancel
// (POST /api/v1/complexes/{id}/open-play-events/{eventID}/cancel). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsCancel(w http.ResponseWriter, r *http.Request, id gen.PathID, eventID gen.EventID) {
	s.app.openPlay.Cancel(w, r)
}

// EventsRegistrationWithdraw implements gen.ServerInterface for eventsRegistrationWithdraw
// (POST /api/v1/complexes/{id}/open-play-events/{eventID}/registrations/{registrationID}/withdraw). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsRegistrationWithdraw(w http.ResponseWriter, r *http.Request, id gen.PathID, eventID gen.EventID, registrationID gen.RegistrationID) {
	s.app.openPlay.Withdraw(w, r)
}

// EventsPublicList implements gen.ServerInterface for eventsPublicList
// (GET /api/v1/public/complexes/{slug}/events). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsPublicList(w http.ResponseWriter, r *http.Request, slug gen.PathSlug) {
	s.app.openPlay.PublicList(w, r)
}

// EventsPublicGet implements gen.ServerInterface for eventsPublicGet
// (GET /api/v1/public/complexes/{slug}/events/{eventID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsPublicGet(w http.ResponseWriter, r *http.Request, slug gen.PathSlug, eventID gen.EventID) {
	s.app.openPlay.PublicGet(w, r)
}

// EventsPublicSignUp implements gen.ServerInterface for eventsPublicSignUp
// (POST /api/v1/public/complexes/{slug}/events/{eventID}/registrations). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsPublicSignUp(w http.ResponseWriter, r *http.Request, slug gen.PathSlug, eventID gen.EventID) {
	s.app.openPlay.PublicSignUp(w, r)
}

// EventsPublicRegistrationStatus implements gen.ServerInterface for eventsPublicRegistrationStatus
// (GET /api/v1/public/event-registrations/status). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsPublicRegistrationStatus(w http.ResponseWriter, r *http.Request, params gen.EventsPublicRegistrationStatusParams) {
	s.app.openPlay.PublicRegistrationStatus(w, r)
}

// EventsPublicRegistrationCancel implements gen.ServerInterface for eventsPublicRegistrationCancel
// (POST /api/v1/public/event-registrations/cancel). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsPublicRegistrationCancel(w http.ResponseWriter, r *http.Request) {
	s.app.openPlay.PublicRegistrationCancel(w, r)
}

// EventsPublicRegistrationCheckout implements gen.ServerInterface for eventsPublicRegistrationCheckout
// (POST /api/v1/public/event-registrations/checkout). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EventsPublicRegistrationCheckout(w http.ResponseWriter, r *http.Request) {
	s.app.openPlay.PublicRegistrationCheckout(w, r)
}

// BookingsGet implements gen.ServerInterface for bookingsGet
// (GET /api/v1/complexes/{id}/bookings/{bookingID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsGet(w http.ResponseWriter, r *http.Request, id gen.PathID, bookingID gen.BookingID) {
	s.app.bookings.Get(w, r)
}

// BookingsUpdate implements gen.ServerInterface for bookingsUpdate
// (PUT /api/v1/complexes/{id}/bookings/{bookingID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsUpdate(w http.ResponseWriter, r *http.Request, id gen.PathID, bookingID gen.BookingID) {
	s.app.bookings.Update(w, r)
}

// BookingsCancel implements gen.ServerInterface for bookingsCancel
// (POST /api/v1/complexes/{id}/bookings/{bookingID}/cancel). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsCancel(w http.ResponseWriter, r *http.Request, id gen.PathID, bookingID gen.BookingID) {
	s.app.bookings.Cancel(w, r)
}

// BookingsConfirmPayment implements gen.ServerInterface for bookingsConfirmPayment
// (POST /api/v1/complexes/{id}/bookings/{bookingID}/confirm-payment). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsConfirmPayment(w http.ResponseWriter, r *http.Request, id gen.PathID, bookingID gen.BookingID, params gen.BookingsConfirmPaymentParams) {
	s.app.bookings.ConfirmPayment(w, r)
}

// BookingsMarkAttended implements gen.ServerInterface for bookingsMarkAttended
// (POST /api/v1/complexes/{id}/bookings/{bookingID}/attended). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsMarkAttended(w http.ResponseWriter, r *http.Request, id gen.PathID, bookingID gen.BookingID) {
	s.app.bookings.MarkAttended(w, r)
}

// BookingsManualRefund implements gen.ServerInterface for bookingsManualRefund
// (POST /api/v1/complexes/{id}/bookings/{bookingID}/manual-refund). Guarded by routeGuards; see the type comment above.
func (s *apiServer) BookingsManualRefund(w http.ResponseWriter, r *http.Request, id gen.PathID, bookingID gen.BookingID, params gen.BookingsManualRefundParams) {
	s.app.bookings.ManualRefund(w, r)
}

// CashSessionsList implements gen.ServerInterface for cashSessionsList
// (GET /api/v1/complexes/{id}/cash-sessions). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CashSessionsList(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.CashSessionsListParams) {
	s.app.cashbox.List(w, r)
}

// CashSessionsOpen implements gen.ServerInterface for cashSessionsOpen
// (POST /api/v1/complexes/{id}/cash-sessions). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CashSessionsOpen(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.CashSessionsOpenParams) {
	s.app.cashbox.Open(w, r)
}

// CashSessionsCurrent implements gen.ServerInterface for cashSessionsCurrent
// (GET /api/v1/complexes/{id}/cash-session). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CashSessionsCurrent(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.cashbox.Current(w, r)
}

// CashSessionsGet implements gen.ServerInterface for cashSessionsGet
// (GET /api/v1/complexes/{id}/cash-sessions/{sessionID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CashSessionsGet(w http.ResponseWriter, r *http.Request, id gen.PathID, sessionID gen.SessionID) {
	s.app.cashbox.Get(w, r)
}

// CashSessionsClose implements gen.ServerInterface for cashSessionsClose
// (POST /api/v1/complexes/{id}/cash-sessions/{sessionID}/close). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CashSessionsClose(w http.ResponseWriter, r *http.Request, id gen.PathID, sessionID gen.SessionID, params gen.CashSessionsCloseParams) {
	s.app.cashbox.Close(w, r)
}

// CashMovementsCreate implements gen.ServerInterface for cashMovementsCreate
// (POST /api/v1/complexes/{id}/cash-sessions/{sessionID}/movements). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CashMovementsCreate(w http.ResponseWriter, r *http.Request, id gen.PathID, sessionID gen.SessionID, params gen.CashMovementsCreateParams) {
	s.app.cashbox.CreateMovement(w, r)
}

// CashMovementsVoid implements gen.ServerInterface for cashMovementsVoid
// (POST /api/v1/complexes/{id}/cash-sessions/{sessionID}/movements/{movementID}/void). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CashMovementsVoid(w http.ResponseWriter, r *http.Request, id gen.PathID, sessionID gen.SessionID, movementID gen.MovementID, params gen.CashMovementsVoidParams) {
	s.app.cashbox.VoidMovement(w, r)
}

// ClientsList implements gen.ServerInterface for clientsList
// (GET /api/v1/complexes/{id}/clients). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ClientsList(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.ClientsListParams) {
	s.app.clients.List(w, r)
}

// ClientsGet implements gen.ServerInterface for clientsGet
// (GET /api/v1/complexes/{id}/clients/{clientID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ClientsGet(w http.ResponseWriter, r *http.Request, id gen.PathID, clientID gen.ClientID) {
	s.app.clients.Get(w, r)
}

// ClientsUpdate implements gen.ServerInterface for clientsUpdate
// (PUT /api/v1/complexes/{id}/clients/{clientID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ClientsUpdate(w http.ResponseWriter, r *http.Request, id gen.PathID, clientID gen.ClientID) {
	s.app.clients.Update(w, r)
}

// CourtsList implements gen.ServerInterface for courtsList
// (GET /api/v1/complexes/{id}/courts). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsList(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.courts.List(w, r)
}

// CourtsCreate implements gen.ServerInterface for courtsCreate
// (POST /api/v1/complexes/{id}/courts). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsCreate(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.courts.Create(w, r)
}

// CourtsDelete implements gen.ServerInterface for courtsDelete
// (DELETE /api/v1/complexes/{id}/courts/{courtID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsDelete(w http.ResponseWriter, r *http.Request, id gen.PathID, courtID gen.CourtID) {
	s.app.courts.Delete(w, r)
}

// CourtsUpdate implements gen.ServerInterface for courtsUpdate
// (PUT /api/v1/complexes/{id}/courts/{courtID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsUpdate(w http.ResponseWriter, r *http.Request, id gen.PathID, courtID gen.CourtID, params gen.CourtsUpdateParams) {
	s.app.courts.Update(w, r)
}

// CourtsBlockSlot implements gen.ServerInterface for courtsBlockSlot
// (POST /api/v1/complexes/{id}/courts/{courtID}/block). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsBlockSlot(w http.ResponseWriter, r *http.Request, id gen.PathID, courtID gen.CourtID) {
	s.app.courts.BlockSlot(w, r)
}

// CourtsUpdatePrices implements gen.ServerInterface for courtsUpdatePrices
// (PUT /api/v1/complexes/{id}/courts/{courtID}/prices). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsUpdatePrices(w http.ResponseWriter, r *http.Request, id gen.PathID, courtID gen.CourtID, params gen.CourtsUpdatePricesParams) {
	s.app.courts.UpdatePrices(w, r)
}

// RealtimeStream implements gen.ServerInterface for realtimeStream
// (GET /api/v1/complexes/{id}/events). Guarded by routeGuards; see the type comment above.
func (s *apiServer) RealtimeStream(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.realtime.Stream(w, r)
}

// ComplexesDisconnectMercadoPago implements gen.ServerInterface for complexesDisconnectMercadoPago
// (DELETE /api/v1/complexes/{id}/mp/connect). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesDisconnectMercadoPago(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.complexes.DisconnectMercadoPago(w, r)
}

// ComplexesConnectMercadoPago implements gen.ServerInterface for complexesConnectMercadoPago
// (POST /api/v1/complexes/{id}/mp/connect). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesConnectMercadoPago(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.complexes.ConnectMercadoPago(w, r)
}

// ComplexesRegisterMercadoPagoOAuthAttempt implements gen.ServerInterface for complexesRegisterMercadoPagoOAuthAttempt
// (POST /api/v1/complexes/{id}/mp/oauth-attempts). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesRegisterMercadoPagoOAuthAttempt(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.complexes.RegisterMercadoPagoOAuthAttempt(w, r)
}

// ComplexesMercadoPagoStatus implements gen.ServerInterface for complexesMercadoPagoStatus
// (GET /api/v1/complexes/{id}/mp/status). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesMercadoPagoStatus(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.complexes.MercadoPagoStatus(w, r)
}

// ComplexesInstagramStatus implements gen.ServerInterface for complexesInstagramStatus
// (GET /api/v1/complexes/{id}/instagram). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesInstagramStatus(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.instagram.Status(w, r)
}

// ComplexesConnectInstagram implements gen.ServerInterface for complexesConnectInstagram
// (POST /api/v1/complexes/{id}/instagram/connect). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesConnectInstagram(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.instagram.Connect(w, r)
}

// ComplexesDisconnectInstagram implements gen.ServerInterface for complexesDisconnectInstagram
// (DELETE /api/v1/complexes/{id}/instagram). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesDisconnectInstagram(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.instagram.Disconnect(w, r)
}

// ComplexesInstagramStories implements gen.ServerInterface for complexesInstagramStories
// (GET /api/v1/complexes/{id}/instagram/stories). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesInstagramStories(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.instagram.StorySettings(w, r)
}

// ComplexesUpdateInstagramStories implements gen.ServerInterface for complexesUpdateInstagramStories
// (PUT /api/v1/complexes/{id}/instagram/stories). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesUpdateInstagramStories(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.instagram.UpdateStorySettings(w, r)
}

// ComplexesInstagramUninstall implements gen.ServerInterface for complexesInstagramUninstall
// (POST /api/v1/instagram/uninstall). Public: Meta signs the request.
func (s *apiServer) ComplexesInstagramUninstall(w http.ResponseWriter, r *http.Request) {
	s.app.instagramDeauth.Uninstall(w, r)
}

// ComplexesInstagramDelete implements gen.ServerInterface for complexesInstagramDelete
// (POST /api/v1/instagram/delete). Public: Meta signs the request.
func (s *apiServer) ComplexesInstagramDelete(w http.ResponseWriter, r *http.Request) {
	s.app.instagramDeauth.Delete(w, r)
}

// ComplexesInstagramCallback implements gen.ServerInterface for complexesInstagramCallback
// (GET /api/v1/instagram/callback). Public: Meta's redirect lands here; the
// state cookie and the attempt it names are the check.
func (s *apiServer) ComplexesInstagramCallback(w http.ResponseWriter, r *http.Request, params gen.ComplexesInstagramCallbackParams) {
	s.app.instagram.Callback(w, r, complexes.InstagramCallback{
		Code:  stringValue(params.Code),
		State: stringValue(params.State),
		Error: stringValue(params.Error),
	})
}

// ReportingExportPaymentsExcel implements gen.ServerInterface for reportingExportPaymentsExcel
// (GET /api/v1/complexes/{id}/reports/export). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ReportingExportPaymentsExcel(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.ReportingExportPaymentsExcelParams) {
	// The handler is deprecated in favour of the export job, and the route
	// still has to be registered until the frontend has switched — the whole
	// point of deprecating rather than deleting it. The marker is what tells
	// every OTHER caller to stop; this one is the route itself.
	s.app.reporting.ExportPaymentsExcel(w, r) //nolint:staticcheck // SA1019: see above
}

// ReportingCreatePaymentsExport implements gen.ServerInterface for reportingCreatePaymentsExport
// (POST /api/v1/complexes/{id}/reports/exports). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ReportingCreatePaymentsExport(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.reporting.CreatePaymentsExport(w, r)
}

// ReportingGetPaymentsExport implements gen.ServerInterface for reportingGetPaymentsExport
// (GET /api/v1/complexes/{id}/reports/exports/{exportID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ReportingGetPaymentsExport(w http.ResponseWriter, r *http.Request, id gen.PathID, exportID gen.ExportID) {
	s.app.reporting.GetPaymentsExport(w, r)
}

// ReportingGetMonthlyReport implements gen.ServerInterface for reportingGetMonthlyReport
// (GET /api/v1/complexes/{id}/reports/monthly). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ReportingGetMonthlyReport(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.ReportingGetMonthlyReportParams) {
	s.app.reporting.GetMonthlyReport(w, r)
}

// ComplexesUpdateSchedules implements gen.ServerInterface for complexesUpdateSchedules
// (PUT /api/v1/complexes/{id}/schedules). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesUpdateSchedules(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.complexes.UpdateSchedules(w, r)
}

// ReportingGetDashboardStats implements gen.ServerInterface for reportingGetDashboardStats
// (GET /api/v1/complexes/{id}/stats). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ReportingGetDashboardStats(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.reporting.GetDashboardStats(w, r)
}

// ReportingGetClientInsights implements gen.ServerInterface for reportingGetClientInsights
// (GET /api/v1/complexes/{id}/stats/clients). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ReportingGetClientInsights(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.reporting.GetClientInsights(w, r)
}

// ReportingGetOccupancyChart implements gen.ServerInterface for reportingGetOccupancyChart
// (GET /api/v1/complexes/{id}/stats/occupancy). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ReportingGetOccupancyChart(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.ReportingGetOccupancyChartParams) {
	s.app.reporting.GetOccupancyChart(w, r)
}

// ReportingGetRevenueChart implements gen.ServerInterface for reportingGetRevenueChart
// (GET /api/v1/complexes/{id}/stats/revenue). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ReportingGetRevenueChart(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.ReportingGetRevenueChartParams) {
	s.app.reporting.GetRevenueChart(w, r)
}

// ComplexesDeleteUpload implements gen.ServerInterface for complexesDeleteUpload
// (DELETE /api/v1/complexes/{id}/uploads). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesDeleteUpload(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.complexes.DeleteUpload(w, r)
}

// ComplexesPresignUpload implements gen.ServerInterface for complexesPresignUpload
// (POST /api/v1/complexes/{id}/uploads/presign). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesPresignUpload(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.complexes.PresignUpload(w, r)
}

// OpenapiGetDocs implements gen.ServerInterface for openapiGetDocs
// (GET /api/v1/docs). Guarded by routeGuards; see the type comment above.
func (s *apiServer) OpenapiGetDocs(w http.ResponseWriter, r *http.Request) {
	s.app.openapi.Docs(w, r)
}

// OpenapiGetCatalog implements gen.ServerInterface for openapiGetCatalog
// (GET /.well-known/api-catalog). Guarded by routeGuards; see the type comment above.
func (s *apiServer) OpenapiGetCatalog(w http.ResponseWriter, r *http.Request) {
	s.app.openapi.Catalog(w, r)
}

// HealthCheck implements gen.ServerInterface for healthCheck
// (GET /api/v1/healthcheck). Guarded by routeGuards; see the type comment above.
func (s *apiServer) HealthCheck(w http.ResponseWriter, r *http.Request) {
	s.app.health.Check(w, r)
}

// LivenessCheck implements gen.ServerInterface for livenessCheck
// (GET /api/v1/livez). Guarded by routeGuards; see the type comment above.
func (s *apiServer) LivenessCheck(w http.ResponseWriter, r *http.Request) {
	s.app.health.Live(w, r)
}

// OpenapiGetJSON implements gen.ServerInterface for openapiGetJSON
// (GET /api/v1/openapi.json). Guarded by routeGuards; see the type comment above.
func (s *apiServer) OpenapiGetJSON(w http.ResponseWriter, r *http.Request) {
	s.app.openapi.JSON(w, r)
}

// OpenapiGetYAML implements gen.ServerInterface for openapiGetYAML
// (GET /api/v1/openapi.yaml). Guarded by routeGuards; see the type comment above.
func (s *apiServer) OpenapiGetYAML(w http.ResponseWriter, r *http.Request) {
	s.app.openapi.YAML(w, r)
}

// PlacesAutocomplete implements gen.ServerInterface for placesAutocomplete
// (GET /api/v1/places/autocomplete). Guarded by routeGuards; see the type comment above.
func (s *apiServer) PlacesAutocomplete(w http.ResponseWriter, r *http.Request, params gen.PlacesAutocompleteParams) {
	s.app.places.Autocomplete(w, r)
}

// PlacesDetails implements gen.ServerInterface for placesDetails
// (GET /api/v1/places/details). Guarded by routeGuards; see the type comment above.
func (s *apiServer) PlacesDetails(w http.ResponseWriter, r *http.Request, params gen.PlacesDetailsParams) {
	s.app.places.Details(w, r)
}

// ProductsList implements gen.ServerInterface for productsList
// (GET /api/v1/complexes/{id}/products). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ProductsList(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.ProductsListParams) {
	s.app.products.List(w, r)
}

// ProductsCreate implements gen.ServerInterface for productsCreate
// (POST /api/v1/complexes/{id}/products). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ProductsCreate(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.ProductsCreateParams) {
	s.app.products.Create(w, r)
}

// ProductsGet implements gen.ServerInterface for productsGet
// (GET /api/v1/complexes/{id}/products/{productID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ProductsGet(w http.ResponseWriter, r *http.Request, id gen.PathID, productID gen.ProductID) {
	s.app.products.Get(w, r)
}

// ProductsUpdate implements gen.ServerInterface for productsUpdate
// (PATCH /api/v1/complexes/{id}/products/{productID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ProductsUpdate(w http.ResponseWriter, r *http.Request, id gen.PathID, productID gen.ProductID, params gen.ProductsUpdateParams) {
	s.app.products.Update(w, r)
}

// ProductsRestock implements gen.ServerInterface for productsRestock
// (POST /api/v1/complexes/{id}/products/{productID}/restock). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ProductsRestock(w http.ResponseWriter, r *http.Request, id gen.PathID, productID gen.ProductID, params gen.ProductsRestockParams) {
	s.app.products.Restock(w, r)
}

// ProductsAdjust implements gen.ServerInterface for productsAdjust
// (POST /api/v1/complexes/{id}/products/{productID}/adjustments). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ProductsAdjust(w http.ResponseWriter, r *http.Request, id gen.PathID, productID gen.ProductID, params gen.ProductsAdjustParams) {
	s.app.products.Adjust(w, r)
}

// ProductsListStockMovements implements gen.ServerInterface for productsListStockMovements
// (GET /api/v1/complexes/{id}/products/{productID}/stock-movements). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ProductsListStockMovements(w http.ResponseWriter, r *http.Request, id gen.PathID, productID gen.ProductID, params gen.ProductsListStockMovementsParams) {
	s.app.products.ListStockMovements(w, r)
}

// SalesList implements gen.ServerInterface for salesList
// (GET /api/v1/complexes/{id}/sales). Guarded by routeGuards; see the type comment above.
func (s *apiServer) SalesList(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.SalesListParams) {
	s.app.sales.List(w, r)
}

// SalesCreate implements gen.ServerInterface for salesCreate
// (POST /api/v1/complexes/{id}/sales). Guarded by routeGuards; see the type comment above.
func (s *apiServer) SalesCreate(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.SalesCreateParams) {
	s.app.sales.Create(w, r)
}

// SalesBookingsDue implements gen.ServerInterface for salesBookingsDue
// (GET /api/v1/complexes/{id}/cash/bookings-due).
func (s *apiServer) SalesBookingsDue(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.sales.BookingsDue(w, r)
}

// SalesGet implements gen.ServerInterface for salesGet
// (GET /api/v1/complexes/{id}/sales/{saleID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) SalesGet(w http.ResponseWriter, r *http.Request, id gen.PathID, saleID gen.SaleID) {
	s.app.sales.Get(w, r)
}

// SalesVoid implements gen.ServerInterface for salesVoid
// (POST /api/v1/complexes/{id}/sales/{saleID}/void). Guarded by routeGuards; see the type comment above.
func (s *apiServer) SalesVoid(w http.ResponseWriter, r *http.Request, id gen.PathID, saleID gen.SaleID, params gen.SalesVoidParams) {
	s.app.sales.Void(w, r)
}

// ComplexesGetPublic implements gen.ServerInterface for complexesGetPublic
// (GET /api/v1/public/complexes/{slug}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesGetPublic(w http.ResponseWriter, r *http.Request, slug gen.PathSlug) {
	s.app.complexes.GetPublic(w, r)
}

// CourtsPublicAvailability implements gen.ServerInterface for courtsPublicAvailability
// (GET /api/v1/public/complexes/{slug}/availability). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsPublicAvailability(w http.ResponseWriter, r *http.Request, slug gen.PathSlug, params gen.CourtsPublicAvailabilityParams) {
	s.app.courts.Availability(w, r)
}

// CourtsPublicNextAvailable implements gen.ServerInterface for courtsPublicNextAvailable
// (GET /api/v1/public/complexes/{slug}/next-available). Guarded by routeGuards; see the type comment above.
func (s *apiServer) CourtsPublicNextAvailable(w http.ResponseWriter, r *http.Request, slug gen.PathSlug, params gen.CourtsPublicNextAvailableParams) {
	s.app.courts.NextAvailable(w, r)
}

// WaitlistJoin implements gen.ServerInterface for waitlistJoin
// (POST /api/v1/public/complexes/{slug}/waitlist). Guarded by routeGuards; see the type comment above.
func (s *apiServer) WaitlistJoin(w http.ResponseWriter, r *http.Request, slug gen.PathSlug) {
	s.app.waitlist.Join(w, r)
}

// WaitlistJoinPlace implements gen.ServerInterface for waitlistJoinPlace
// (POST /api/v1/public/complexes/{slug}/waitlist/places). Guarded by routeGuards; see the type comment above.
func (s *apiServer) WaitlistJoinPlace(w http.ResponseWriter, r *http.Request, slug gen.PathSlug) {
	s.app.placeWaitlist.Join(w, r)
}

// EmailUnsubscribe implements gen.ServerInterface for emailUnsubscribe
// (POST /api/v1/public/email/unsubscribe). Guarded by routeGuards; see the type comment above.
func (s *apiServer) EmailUnsubscribe(w http.ResponseWriter, r *http.Request, params gen.EmailUnsubscribeParams) {
	s.app.emailUnsubscribe.Unsubscribe(w, r, params.Token)
}

// LeadsCaptureAbandonedRegistration implements gen.ServerInterface for leadsCaptureAbandonedRegistration
// (POST /api/v1/public/leads/abandoned-registration). Guarded by routeGuards; see the type comment above.
func (s *apiServer) LeadsCaptureAbandonedRegistration(w http.ResponseWriter, r *http.Request) {
	s.app.leads.CaptureAbandonedRegistration(w, r)
}

// PublicsiteSitemap implements gen.ServerInterface for publicsiteSitemap
// (GET /api/v1/sitemap.xml). Guarded by routeGuards; see the type comment above.
func (s *apiServer) PublicsiteSitemap(w http.ResponseWriter, r *http.Request) {
	s.app.publicsite.Sitemap(w, r)
}

// PublicsiteHubs implements gen.ServerInterface for publicsiteHubs
// (GET /api/v1/public/hubs). Guarded by routeGuards; see the type comment above.
func (s *apiServer) PublicsiteHubs(w http.ResponseWriter, r *http.Request) {
	s.app.publicsite.HubsJSON(w, r)
}

// PublicsiteCityHubData implements gen.ServerInterface for publicsiteCityHubData
// (GET /api/v1/public/hubs/{city}/data). Guarded by routeGuards; see the type comment above.
func (s *apiServer) PublicsiteCityHubData(w http.ResponseWriter, r *http.Request, city gen.PathCity) {
	s.app.publicsite.CityHubJSON(w, r)
}

// ComplexesSlugAvailable implements gen.ServerInterface for complexesSlugAvailable
// (GET /api/v1/slug-available). Guarded by routeGuards; see the type comment above.
func (s *apiServer) ComplexesSlugAvailable(w http.ResponseWriter, r *http.Request, params gen.ComplexesSlugAvailableParams) {
	s.app.complexes.SlugAvailable(w, r)
}

// PaymentsMercadoPagoWebhook implements gen.ServerInterface for paymentsMercadoPagoWebhook
// (POST /api/v1/webhooks/mercadopago). Guarded by routeGuards; see the type comment above.
func (s *apiServer) PaymentsMercadoPagoWebhook(w http.ResponseWriter, r *http.Request, params gen.PaymentsMercadoPagoWebhookParams) {
	s.app.payments.MercadoPagoWebhook(w, r)
}

// SocialPutPost implements gen.ServerInterface for socialPutPost
// (PUT /api/v1/social/posts/{id}). It is public: the handler checks the GitHub
// OIDC token itself, because the caller has no session.
func (s *apiServer) SocialPutPost(w http.ResponseWriter, r *http.Request, id gen.SocialPostID) {
	s.app.social.PutPost(w, r, id)
}

// SocialPutMedia implements gen.ServerInterface for socialPutMedia
// (PUT /api/v1/social/posts/{id}/media/{name}). Public, OIDC-authenticated in the handler.
func (s *apiServer) SocialPutMedia(w http.ResponseWriter, r *http.Request, id gen.SocialPostID, name gen.SocialMediaName) {
	s.app.social.PutMedia(w, r, id, name)
}

// SocialReconcile implements gen.ServerInterface for socialReconcile
// (POST /api/v1/social/reconcile). Public, OIDC-authenticated in the handler.
func (s *apiServer) SocialReconcile(w http.ResponseWriter, r *http.Request) {
	s.app.social.Reconcile(w, r)
}

// SocialThreadsConnect implements gen.ServerInterface for socialThreadsConnect
// (GET /api/v1/social/threads/connect). Superadmin only, by the route guard.
func (s *apiServer) SocialThreadsConnect(w http.ResponseWriter, r *http.Request) {
	s.app.socialThreads.Connect(w, r)
}

// SocialThreadsUninstall implements gen.ServerInterface for socialThreadsUninstall
// (POST /api/v1/social/threads/uninstall). Public: Meta signs the request.
func (s *apiServer) SocialThreadsUninstall(w http.ResponseWriter, r *http.Request) {
	s.app.socialThreadsDeauth.Uninstall(w, r)
}

// SocialThreadsDelete implements gen.ServerInterface for socialThreadsDelete
// (POST /api/v1/social/threads/delete). Public: Meta signs the request.
func (s *apiServer) SocialThreadsDelete(w http.ResponseWriter, r *http.Request) {
	s.app.socialThreadsDeauth.Delete(w, r)
}

// SocialThreadsCallback implements gen.ServerInterface for socialThreadsCallback
// (GET /api/v1/social/threads/callback). Public: Meta's redirect lands here.
func (s *apiServer) SocialThreadsCallback(w http.ResponseWriter, r *http.Request, params gen.SocialThreadsCallbackParams) {
	s.app.socialThreads.Callback(w, r, social.ThreadsCallback{
		Code:      stringValue(params.Code),
		State:     stringValue(params.State),
		ErrorCode: stringValue(params.Error),
	})
}

func stringValue(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// TournamentsList implements gen.ServerInterface for tournamentsList
// (GET /api/v1/complexes/{id}/tournaments). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsList(w http.ResponseWriter, r *http.Request, id gen.PathID, params gen.TournamentsListParams) {
	s.app.tournaments.List(w, r)
}

// TournamentsCreate implements gen.ServerInterface for tournamentsCreate
// (POST /api/v1/complexes/{id}/tournaments). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsCreate(w http.ResponseWriter, r *http.Request, id gen.PathID) {
	s.app.tournaments.Create(w, r)
}

// TournamentsGet implements gen.ServerInterface for tournamentsGet
// (GET /api/v1/complexes/{id}/tournaments/{tournamentID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsGet(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID) {
	s.app.tournaments.Get(w, r)
}

// TournamentsCancel implements gen.ServerInterface for tournamentsCancel
// (POST /api/v1/complexes/{id}/tournaments/{tournamentID}/cancel). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsCancel(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID) {
	s.app.tournaments.Cancel(w, r)
}

// TournamentsCategoryCancel implements gen.ServerInterface for tournamentsCategoryCancel
// (POST /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/cancel). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsCategoryCancel(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, categoryID gen.CategoryID) {
	s.app.tournaments.CancelCategory(w, r)
}

// TournamentsPairWithdraw implements gen.ServerInterface for tournamentsPairWithdraw
// (POST /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/pairs/{registrationID}/withdraw). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsPairWithdraw(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, categoryID gen.CategoryID, registrationID gen.RegistrationID) {
	s.app.tournaments.WithdrawPair(w, r)
}

// TournamentsDrawGenerate implements gen.ServerInterface for tournamentsDrawGenerate
// (POST /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/draw). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsDrawGenerate(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, categoryID gen.CategoryID) {
	s.app.tournaments.GenerateDraw(w, r)
}

// TournamentsDrawMove implements gen.ServerInterface for tournamentsDrawMove
// (POST /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/draw/move). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsDrawMove(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, categoryID gen.CategoryID) {
	s.app.tournaments.MovePair(w, r)
}

// TournamentsCategoryCourtFee implements gen.ServerInterface for tournamentsCategoryCourtFee
// (PUT /api/v1/complexes/{id}/tournaments/{tournamentID}/categories/{categoryID}/court-fee). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsCategoryCourtFee(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, categoryID gen.CategoryID) {
	s.app.tournaments.SetCourtFee(w, r)
}

// TournamentsMatchCourtFeeCharge implements gen.ServerInterface for tournamentsMatchCourtFeeCharge
// (PUT /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/court-fee/{side}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsMatchCourtFeeCharge(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, matchID gen.MatchID, side gen.TournamentsMatchCourtFeeChargeParamsSide) {
	s.app.tournaments.ChargeCourtFee(w, r)
}

// TournamentsMatchCourtFeeUndo implements gen.ServerInterface for tournamentsMatchCourtFeeUndo
// (DELETE /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/court-fee/{side}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsMatchCourtFeeUndo(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, matchID gen.MatchID, side gen.TournamentsMatchCourtFeeUndoParamsSide) {
	s.app.tournaments.UndoCourtFee(w, r)
}

// TournamentsMatchResult implements gen.ServerInterface for tournamentsMatchResult
// (PUT /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/result). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsMatchResult(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, matchID gen.MatchID) {
	s.app.tournaments.SetResult(w, r)
}

// TournamentsMatchUnschedule implements gen.ServerInterface for tournamentsMatchUnschedule
// (DELETE /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/schedule). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsMatchUnschedule(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, matchID gen.MatchID) {
	s.app.tournaments.UnscheduleMatch(w, r)
}

// TournamentsMatchSchedule implements gen.ServerInterface for tournamentsMatchSchedule
// (PUT /api/v1/complexes/{id}/tournaments/{tournamentID}/matches/{matchID}/schedule). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsMatchSchedule(w http.ResponseWriter, r *http.Request, id gen.PathID, tournamentID gen.TournamentID, matchID gen.MatchID) {
	s.app.tournaments.ScheduleMatch(w, r)
}

// TournamentsPublicList implements gen.ServerInterface for tournamentsPublicList
// (GET /api/v1/public/complexes/{slug}/tournaments). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsPublicList(w http.ResponseWriter, r *http.Request, slug gen.PathSlug) {
	s.app.tournaments.PublicList(w, r)
}

// TournamentsPublicGet implements gen.ServerInterface for tournamentsPublicGet
// (GET /api/v1/public/complexes/{slug}/tournaments/{tournamentID}). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsPublicGet(w http.ResponseWriter, r *http.Request, slug gen.PathSlug, tournamentID gen.TournamentID) {
	s.app.tournaments.PublicGet(w, r)
}

// TournamentsPublicSignUp implements gen.ServerInterface for tournamentsPublicSignUp
// (POST /api/v1/public/complexes/{slug}/tournaments/{tournamentID}/categories/{categoryID}/pairs). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsPublicSignUp(w http.ResponseWriter, r *http.Request, slug gen.PathSlug, tournamentID gen.TournamentID, categoryID gen.CategoryID) {
	s.app.tournaments.PublicSignUp(w, r)
}

// TournamentsPublicRegistrationStatus implements gen.ServerInterface for tournamentsPublicRegistrationStatus
// (GET /api/v1/public/tournament-registrations/status). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsPublicRegistrationStatus(w http.ResponseWriter, r *http.Request, params gen.TournamentsPublicRegistrationStatusParams) {
	s.app.tournaments.PublicRegistrationStatus(w, r)
}

// TournamentsPublicRegistrationCancel implements gen.ServerInterface for tournamentsPublicRegistrationCancel
// (POST /api/v1/public/tournament-registrations/cancel). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsPublicRegistrationCancel(w http.ResponseWriter, r *http.Request) {
	s.app.tournaments.PublicRegistrationCancel(w, r)
}

// TournamentsPublicRegistrationCheckout implements gen.ServerInterface for tournamentsPublicRegistrationCheckout
// (POST /api/v1/public/tournament-registrations/checkout). Guarded by routeGuards; see the type comment above.
func (s *apiServer) TournamentsPublicRegistrationCheckout(w http.ResponseWriter, r *http.Request) {
	s.app.tournaments.PublicRegistrationCheckout(w, r)
}
