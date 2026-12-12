package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/cc-select/cc-select/internal/secrets"
)

func TestProbeSavedCredential(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	var calls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("X-Api-Key") != "fake-secret" {
			t.Error("missing saved credential")
		}
		_, _ = w.Write([]byte(`{"model":"m"}`))
	}))
	defer target.Close()
	service := secrets.ServiceFor("p", "ANTHROPIC_API_KEY")
	ref := config.KeychainPlaceholderPrefix + service
	cfg := config.Default()
	cfg.Providers["p"] = config.Provider{ID: "p", Env: map[string]string{"ANTHROPIC_API_KEY": ref, "ANTHROPIC_BASE_URL": target.URL}}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	old := profile.SecretGetter
	defer func() { profile.SecretGetter = old }()
	lookups := 0
	profile.SecretGetter = func(s string) (string, error) {
		lookups++
		if s != service {
			t.Fatal("unexpected service")
		}
		return "fake-secret", nil
	}
	probe := func(id, url, key string) int {
		body, _ := json.Marshal(map[string]any{"providerId": id, "env": map[string]string{"ANTHROPIC_BASE_URL": url, "ANTHROPIC_MODEL": "m", "ANTHROPIC_API_KEY": key}})
		rec := httptest.NewRecorder()
		Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/providers/probe", strings.NewReader(string(body))))
		if strings.Contains(rec.Body.String(), "fake-secret") {
			t.Error("response contained credential")
		}
		return rec.Code
	}
	if probe("p", target.URL, ref) != 200 || calls.Load() != 1 || lookups != 1 {
		t.Errorf("valid probe: calls=%d lookups=%d", calls.Load(), lookups)
	}
	if probe("", target.URL, ref) != 400 || probe("p", target.URL+"/other", ref) != 400 || probe("p", target.URL, ref+"x") != 400 || calls.Load() != 1 || lookups != 1 {
		t.Error("expected rejection before keychain or network")
	}
	profile.SecretGetter = func(s string) (string, error) { return "", errors.New("fake-secret") }
	if probe("p", target.URL, ref) != 400 || calls.Load() != 1 {
		t.Error("keychain failure must block probe")
	}
}

func TestProbeDoesNotRedirectCredentials(t *testing.T) {
	var calls atomic.Int32
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer receiver.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, receiver.URL, 307) }))
	defer origin.Close()
	body := `{"env":{"ANTHROPIC_API_KEY":"fake-secret","ANTHROPIC_MODEL":"m","ANTHROPIC_BASE_URL":"` + origin.URL + `"}}`
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/providers/probe", strings.NewReader(body)))
	if calls.Load() != 0 {
		t.Fatal("contacted redirect target")
	}
}
