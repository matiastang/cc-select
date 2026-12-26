package web

import (
	"errors"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/cc-select/cc-select/internal/secrets"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestKeychainFailureDoesNotActivateOrPersist(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", d+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", d+"/claude")
	cfg := config.Default()
	cfg.Providers["old"] = config.Provider{ID: "old", Env: map[string]string{config.AuthTokenVar: "test"}}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	useProviderStore(t, deniedStore{secrets.NewFake()})
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/v1/keychain", strings.NewReader(`{"enabled":true}`)))
	pr, err := prefs.Load()
	if err != nil || pr.KeychainEnabled || rec.Code != 500 {
		t.Error("failed migration enabled keychain", err, rec.Code)
	}
	if err := prefs.Save(&prefs.Prefs{KeychainEnabled: true}); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	body := `{"id":"p","settings":{"env":{"ANTHROPIC_AUTH_TOKEN":"fake"}}}`
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/providers", strings.NewReader(body)))
	if rec.Code != 500 {
		t.Errorf("failed keychain save returned %d", rec.Code)
	}
	for _, path := range []string{d + "/providers.json", d + "/profiles/p/settings.json"} {
		if b, _ := os.ReadFile(path); strings.Contains(string(b), "fake") {
			t.Error("plaintext saved", path)
		}
	}
}

func TestUnboundKeychainReferencesRejectedOnSave(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", d+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", d+"/claude")
	old := profile.SecretGetter
	defer func() { profile.SecretGetter = old }()
	profile.SecretGetter = func(string) (string, error) { t.Fatal("unexpected lookup"); return "", nil }
	rec := httptest.NewRecorder()
	body := `{"id":"p","settings":{"env":{"ANTHROPIC_AUTH_TOKEN":"$keychain:cc-select:other:ANTHROPIC_AUTH_TOKEN"}}}`
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/providers", strings.NewReader(body)))
	if rec.Code < 400 {
		t.Fatal("unbound reference saved", rec.Code)
	}
}

type deniedStore struct{ secrets.SecretStore }

func (deniedStore) Set(string, string) error { return errors.New("locked") }
