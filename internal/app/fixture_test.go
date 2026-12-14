package app

import (
	"aidanwoods.dev/go-paseto"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/razzie-cloud/gomoku/internal/config"
	"github.com/razzie-cloud/gomoku/internal/gatewayidentity"
	"github.com/razzie-cloud/gomoku/internal/health"
	"github.com/razzie-cloud/gomoku/internal/store"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type httpFixture struct {
	dropNextMutation atomic.Bool
	handler          http.Handler
	key              paseto.V4AsymmetricSecretKey
	kid              string
	owner            string
	cfg              config.Config
}

func newHTTPFixture(t *testing.T, storage *store.Store) *httpFixture {
	t.Helper()
	f := &httpFixture{key: paseto.NewV4AsymmetricSecretKey(), owner: uuid.NewString(), cfg: config.Config{
		Origin: "https://gomoku.example", ShareOrigin: "https://shared-gomoku.example", LandingOrigin: "https://home.example",
	}}
	sum := sha256.Sum256(f.key.Public().ExportBytes())
	f.kid = hex.EncodeToString(sum[:16])
	now := time.Now().UTC().Truncate(time.Second)
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/paseto-keys" {
			t.Error("unexpected key discovery route")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": "https://auth.example", "expires_at": now.Add(5 * time.Minute),
			"keys": []map[string]any{{"kid": f.kid, "public_key": f.key.Public().ExportHex(), "not_before": now.Add(-time.Hour), "expires_at": now.Add(time.Hour)}},
		})
	}))
	t.Cleanup(gateway.Close)
	f.cfg.AccessGatewayURL = gateway.URL
	verifier, err := gatewayidentity.New(t.Context(), gateway.URL, f.cfg.Origin)
	if err != nil {
		t.Fatal(err)
	}
	f.handler, err = New(f.cfg, storage, verifier, health.New())
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *httpFixture) sign(r *http.Request, user string, admin bool) {
	now := time.Now().UTC().Truncate(time.Second)
	token := paseto.NewToken()
	token.SetIssuer("https://auth.example")
	token.SetAudience(f.cfg.Origin)
	token.SetSubject(user)
	token.SetIssuedAt(now)
	token.SetNotBefore(now)
	token.SetExpiration(now.Add(time.Minute))
	token.SetString("name", "alice")
	token.SetString("method", r.Method)
	token.SetString("uri", r.URL.RequestURI())
	_ = token.Set("admin", admin)
	token.SetFooter([]byte(f.kid))
	r.Header.Set(gatewayidentity.Header, token.V4Sign(f.key, nil))
	r.Header.Set("X-Auth-Request-User", user)
	r.Header.Set("X-Auth-Request-Name", "alice")
}

func response(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, request)
	return w
}
