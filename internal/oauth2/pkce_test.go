package oauth2

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"
)

func TestNewPKCEChallenge(t *testing.T) {
	p, err := NewPKCEChallenge()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verifier must be base64url without padding
	if strings.Contains(p.CodeVerifier, "=") {
		t.Errorf("code_verifier must not contain padding, got %q", p.CodeVerifier)
	}
	if strings.Contains(p.CodeVerifier, "+") || strings.Contains(p.CodeVerifier, "/") {
		t.Errorf("code_verifier must use URL-safe base64, got %q", p.CodeVerifier)
	}

	// Decoded verifier is 32 bytes
	decoded, err := base64.RawURLEncoding.DecodeString(p.CodeVerifier)
	if err != nil {
		t.Fatalf("code_verifier is not valid base64url: %v", err)
	}
	if len(decoded) != 32 {
		t.Errorf("expected 32-byte verifier, got %d bytes", len(decoded))
	}

	// Challenge is deterministic: BASE64URL(SHA256(verifier))
	sum := sha256.Sum256([]byte(p.CodeVerifier))
	wantChallenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if p.CodeChallenge != wantChallenge {
		t.Errorf("challenge mismatch: want %q got %q", wantChallenge, p.CodeChallenge)
	}

	if p.Method != "S256" {
		t.Errorf("expected method S256, got %q", p.Method)
	}
}

func TestNewPKCEChallengeUniqueness(t *testing.T) {
	p1, _ := NewPKCEChallenge()
	p2, _ := NewPKCEChallenge()
	if p1.CodeVerifier == p2.CodeVerifier {
		t.Error("two PKCE challenges should not produce the same verifier")
	}
}
