package oauth2

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// PKCEChallenge holds the PKCE code_verifier and code_challenge pair for an auth request.
type PKCEChallenge struct {
	CodeVerifier  string
	CodeChallenge string
	Method        string
}

// NewPKCEChallenge generates a cryptographically random PKCE challenge using S256.
func NewPKCEChallenge() (*PKCEChallenge, error) {
	verifierBytes := make([]byte, 32)
	if _, err := rand.Read(verifierBytes); err != nil {
		return nil, err
	}
	verifier := base64.RawURLEncoding.EncodeToString(verifierBytes)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	return &PKCEChallenge{
		CodeVerifier:  verifier,
		CodeChallenge: challenge,
		Method:        "S256",
	}, nil
}
