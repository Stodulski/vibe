package complexes

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/stodulski/vibe-server/internal/audit"
	"github.com/stodulski/vibe-server/internal/httpx"
	"github.com/stodulski/vibe-server/internal/social"
)

// This file answers the two callbacks Meta sends for the Instagram app: the
// owner removed Vibe from their Instagram settings (deauthorize), or asked for
// their data to be deleted. Meta sends them with no session, so the
// signed_request, keyed by the app secret, is the authentication.

const instagramDeauthMaxBody = 16 << 10

// InstagramDeauthConfig tunes the callbacks.
type InstagramDeauthConfig struct {
	// AppSecret verifies signed_request; empty answers 501. It is never logged
	// or returned. The callbacks work with the connect flag off: an owner may
	// take access back at any time.
	AppSecret string
	// StatusURL is the page the data-deletion answer points the owner to.
	StatusURL      string
	TrustedProxies httpx.TrustedProxies
	Now            func() time.Time
}

// InstagramDeauth serves the callbacks.
type InstagramDeauth struct {
	store   InstagramStore
	audit   Recorder
	respond *httpx.Responder
	logger  *slog.Logger
	cfg     InstagramDeauthConfig
}

// NewInstagramDeauth returns the callbacks.
func NewInstagramDeauth(store InstagramStore, auditor Recorder, cfg InstagramDeauthConfig, respond *httpx.Responder, logger *slog.Logger) *InstagramDeauth {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &InstagramDeauth{store: store, audit: auditor, respond: respond, logger: logger, cfg: cfg}
}

// Uninstall handles POST /api/v1/instagram/uninstall.
func (d *InstagramDeauth) Uninstall(w http.ResponseWriter, r *http.Request) {
	if d.disconnect(w, r, "instagram_deauthorized") {
		d.respond.JSON(w, r, http.StatusOK, httpx.Envelope{})
	}
}

// Delete handles POST /api/v1/instagram/delete: it answers with the status page
// and the confirmation code Meta shows the owner.
func (d *InstagramDeauth) Delete(w http.ResponseWriter, r *http.Request) {
	if !d.disconnect(w, r, "instagram_data_deletion") {
		return
	}
	code, err := social.NewConfirmationCode()
	if err != nil {
		d.respond.ServerError(w, r, err)
		return
	}
	d.logger.Info("instagram: data deletion confirmed", "confirmation_code", code)
	d.respond.JSON(w, r, http.StatusOK, httpx.Envelope{"url": d.cfg.StatusURL, "confirmation_code": code})
}

// disconnect verifies the signed request and removes every connection to the
// account it names. An account no complex is connected to still succeeds, so
// Meta does not retry it. It reports false after writing the refusal itself.
func (d *InstagramDeauth) disconnect(w http.ResponseWriter, r *http.Request, action string) bool {
	if d.cfg.AppSecret == "" {
		d.respond.Refuse(w, r, httpx.NotImplemented("instagram is not configured: INSTAGRAM_APP_SECRET must be set"))
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, instagramDeauthMaxBody)
	if err := r.ParseForm(); err != nil {
		d.respond.BadRequest(w, r, err)
		return false
	}
	payload, err := social.ParseSignedRequest(r.PostForm.Get("signed_request"), d.cfg.AppSecret)
	if err != nil {
		d.logger.Warn("instagram: callback refused", "action", action, "error", err)
		d.respond.Refuse(w, r, httpx.BadRequest("signed_request is not signed by this app"))
		return false
	}
	// A callback delivered late, or sent again, must not remove a connection
	// the owner made after it was signed.
	signedAt := d.cfg.Now()
	if payload.IssuedAt > 0 {
		signedAt = time.Unix(payload.IssuedAt, 0)
	}
	complexes, err := d.store.DeleteInstagramConnectionsOfUser(r.Context(), payload.UserID.String(), signedAt)
	if err != nil {
		d.respond.ServerError(w, r, err)
		return false
	}
	if len(complexes) == 0 {
		// Meta still gets a 200, so this line is the only trace of a request
		// that named an account Vibe does not recognise.
		d.logger.Warn("instagram: meta callback matched no connection", "action", action)
	}
	d.logger.Info("instagram: meta callback handled", "action", action, "disconnected", len(complexes))
	for _, id := range complexes {
		d.audit.Record(audit.Entry{
			ComplexID: &id, Action: action, EntityType: "complex", EntityID: &id,
			IPAddress: httpx.ClientIPFrom(r, d.cfg.TrustedProxies),
		})
	}
	return true
}
