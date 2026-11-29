package auth

import (
	"testing"
)

func TestVerifyingANewOwnersEmailStartsTheirSession(t *testing.T) {
	f := newFixture(t)
	u, link := seedVerificationLink(t, f, "owner", false)

	session, err := f.service.VerifyEmail(t.Context(), Actor{}, link)
	if err != nil {
		t.Fatalf("VerifyEmail: %v", err)
	}
	if session == nil {
		t.Fatal("verifying a new owner's address started no session; they had to sign in again")
	}
	if session.User.ID != u.ID {
		t.Errorf("session belongs to %s, want the verified owner %s", session.User.ID, u.ID)
	}
	if session.AccessToken == "" || session.RefreshToken == "" {
		t.Errorf("session is missing a token: %+v", session)
	}
}

// A verification link proves control of the inbox once, for the account that
// just signed up. Any other case keeps the old answer: verified, now sign in.
func TestVerifyingStartsNoSessionOutsideAFirstOwnerVerification(t *testing.T) {
	cases := []struct {
		name     string
		role     string
		verified bool
		active   bool
	}{
		{name: "already verified", role: "owner", verified: true, active: true},
		{name: "deactivated account", role: "owner", verified: false, active: false},
		{name: "superadmin", role: "superadmin", verified: false, active: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			u, link := seedVerificationLink(t, f, tc.role, tc.verified)
			u.IsActive = tc.active

			session, err := f.service.VerifyEmail(t.Context(), Actor{}, link)
			if err != nil {
				t.Fatalf("VerifyEmail: %v", err)
			}
			if session != nil {
				t.Errorf("VerifyEmail started a session for %s", tc.name)
			}
		})
	}
}
