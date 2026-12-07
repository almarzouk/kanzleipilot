package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword("korrekt-Pferd-Batterie")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$") {
		t.Fatalf("unexpected format %q", h)
	}
	tests := []struct {
		pw   string
		want bool
	}{{"korrekt-Pferd-Batterie", true}, {"korrekt-pferd-batterie", false}, {"", false}}
	for _, tt := range tests {
		got, err := VerifyPassword(tt.pw, h)
		if err != nil || got != tt.want {
			t.Errorf("VerifyPassword(%q) = %v, %v; want %v", tt.pw, got, err, tt.want)
		}
	}
	if _, err := VerifyPassword("x", "$bcrypt$foo"); err == nil {
		t.Error("expected error for foreign hash")
	}
}

func TestPasswordPolicy(t *testing.T) {
	for pw, ok := range map[string]bool{"kurz": false, "elfzeichen1": false, "zwoelfzeichen": true} {
		if err := ValidatePasswordPolicy(pw); (err == nil) != ok {
			t.Errorf("policy(%q) err=%v", pw, err)
		}
	}
}

func TestAccessToken(t *testing.T) {
	iss := NewIssuer([]byte(strings.Repeat("s", 32)), 15*time.Minute)
	uid, fid, cid := uuid.New(), uuid.New(), uuid.New()
	now := time.Now()
	tok, exp, err := iss.Issue(uid, fid, "mandant", &cid, true, now)
	if err != nil {
		t.Fatal(err)
	}
	if exp.Sub(now) != 15*time.Minute {
		t.Errorf("ttl = %v", exp.Sub(now))
	}
	c, err := iss.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.Subject != uid.String() || c.FirmID != fid || c.Role != "mandant" || c.ClientID == nil || *c.ClientID != cid || !c.Demo {
		t.Errorf("claims mismatch: %+v", c)
	}
	// Expired token is rejected.
	old, _, _ := iss.Issue(uid, fid, "berater", nil, false, now.Add(-time.Hour))
	if _, err := iss.Parse(old); err == nil {
		t.Error("expired token accepted")
	}
	// Token signed with another secret is rejected.
	other := NewIssuer([]byte(strings.Repeat("x", 32)), time.Minute)
	forged, _, _ := other.Issue(uid, fid, "berater", nil, false, now)
	if _, err := iss.Parse(forged); err == nil {
		t.Error("forged token accepted")
	}
}

func TestRefreshToken(t *testing.T) {
	a, ha, err := NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _, _ := NewRefreshToken()
	if a == b {
		t.Error("tokens must be random")
	}
	if string(HashRefreshToken(a)) != string(ha) {
		t.Error("hash mismatch")
	}
}
