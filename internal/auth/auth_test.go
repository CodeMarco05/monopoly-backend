package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/google/uuid"
)

func TestAuthenticate(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.New()

	// A minimal provider: discovery, keys and userinfo.
	var issuer string
	mux := http.NewServeMux()
	reply := func(path string, body func() any) {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(body())
		})
	}
	reply("/.well-known/openid-configuration", func() any {
		return map[string]any{
			"issuer": issuer, "jwks_uri": issuer + "/jwks", "userinfo_endpoint": issuer + "/userinfo",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		}
	})
	reply("/jwks", func() any {
		return jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}}
	})
	reply("/userinfo", func() any {
		return map[string]string{"sub": id.String(), "preferred_username": "ada", "name": "Ada L"}
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	issuer = server.URL

	o, err := NewOIDC(t.Context(), issuer, "api")
	if err != nil {
		t.Fatal(err)
	}

	sign := func(k *rsa.PrivateKey, typ string, change func(map[string]any)) string {
		claims := map[string]any{
			"iss": issuer, "aud": []string{"api"}, "sub": id.String(),
			"exp": time.Now().Add(time.Hour).Unix(),
		}
		change(claims)
		signer, err := jose.NewSigner(
			jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: k, KeyID: "k"}},
			(&jose.SignerOptions{}).WithType(jose.ContentType(typ)))
		if err != nil {
			t.Fatal(err)
		}
		payload, _ := json.Marshal(claims)
		jws, err := signer.Sign(payload)
		if err != nil {
			t.Fatal(err)
		}
		token, _ := jws.CompactSerialize()
		return token
	}
	keep := func(map[string]any) {}
	set := func(k string, v any) func(map[string]any) {
		return func(c map[string]any) { c[k] = v }
	}

	valid := sign(key, "at+jwt", keep)
	identity, err := o.Authenticate(t.Context(), valid)
	if err != nil || identity.ID != id {
		t.Fatalf("valid token: %v %v", identity, err)
	}
	profile, err := o.Profile(t.Context(), valid, id)
	if err != nil || profile != (Profile{Username: "ada", DisplayName: "Ada L"}) {
		t.Fatalf("profile: %+v %v", profile, err)
	}

	for name, token := range map[string]string{
		"garbage":        "x.y.z",
		"ID token":       sign(key, "JWT", keep),
		"wrong key":      sign(otherKey, "at+jwt", keep),
		"wrong audience": sign(key, "at+jwt", set("aud", "other")),
		"wrong issuer":   sign(key, "at+jwt", set("iss", "https://evil.example")),
		"expired":        sign(key, "at+jwt", set("exp", time.Now().Add(-time.Hour).Unix())),
		"machine":        sign(key, "at+jwt", set("sub", "client-abc")),
	} {
		if _, err := o.Authenticate(t.Context(), token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
