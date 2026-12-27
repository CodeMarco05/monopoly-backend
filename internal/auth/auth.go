// Package auth verifies the tokens of an OpenID Connect provider such as
// Pocket ID. The API is a resource server: clients log in at the provider
// and send the access token as a bearer token.
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

// ErrInvalidToken reports a token that must not be accepted.
var ErrInvalidToken = errors.New("invalid token")

// Identity is who a verified token belongs to.
type Identity struct {
	ID      uuid.UUID // the "sub" claim
	Expires time.Time
}

// Profile is what the provider tells about a user.
type Profile struct {
	Username    string
	DisplayName string
}

// OIDC verifies access tokens of one issuer.
type OIDC struct {
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
	client   *http.Client
}

// NewOIDC loads the provider's configuration. audience is the value the
// "aud" claim must contain: the client ID, or the resource URI if the
// provider has an API registered for this server.
func NewOIDC(ctx context.Context, issuer, audience string) (*OIDC, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, client), issuer)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC provider: %w", err)
	}
	return &OIDC{
		provider: provider,
		verifier: provider.Verifier(&oidc.Config{ClientID: audience}),
		client:   client,
	}, nil
}

// Authenticate checks signature, issuer, audience, expiry and type of an
// access token.
func (o *OIDC) Authenticate(ctx context.Context, token string) (Identity, error) {
	verified, err := o.verifier.Verify(oidc.ClientContext(ctx, o.client), token)
	if err != nil {
		return Identity{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	// ID tokens can have the same audience, but must not grant access.
	if !isAccessToken(token) {
		return Identity{}, fmt.Errorf("%w: not an access token", ErrInvalidToken)
	}
	// Machine tokens have a subject like "client-...", which is no user.
	id, err := uuid.Parse(verified.Subject)
	if err != nil {
		return Identity{}, fmt.Errorf("%w: subject is not a user ID", ErrInvalidToken)
	}
	return Identity{ID: id, Expires: verified.Expiry}, nil
}

// Profile asks the provider's userinfo endpoint about the token's user.
func (o *OIDC) Profile(ctx context.Context, token string, id uuid.UUID) (Profile, error) {
	source := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	info, err := o.provider.UserInfo(oidc.ClientContext(ctx, o.client), source)
	if err != nil {
		return Profile{}, fmt.Errorf("fetch userinfo: %w", err)
	}
	var claims struct {
		Username    string `json:"preferred_username"`
		Name        string `json:"name"`
		DisplayName string `json:"display_name"`
	}
	if err := info.Claims(&claims); err != nil {
		return Profile{}, fmt.Errorf("read userinfo: %w", err)
	}
	if info.Subject != id.String() {
		return Profile{}, fmt.Errorf("%w: userinfo is about another user", ErrInvalidToken)
	}
	p := Profile{Username: claims.Username, DisplayName: claims.DisplayName}
	if p.DisplayName == "" {
		p.DisplayName = claims.Name
	}
	return p, nil
}

// isAccessToken checks the header type of RFC 9068. The header is part of
// the signed data, so it can be trusted after verification.
func isAccessToken(token string) bool {
	typ := strings.ToLower(headerType(token))
	return typ == "at+jwt" || typ == "application/at+jwt"
}
