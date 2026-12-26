package web

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/secrets"
)

type interruptedMigration struct {
	secrets.SecretStore
	written string
}

func (s *interruptedMigration) Set(service, value string) error {
	if s.written != "" {
		return errors.New("cancelled")
	}
	s.written = service
	return s.SecretStore.Set(service, value)
}

func TestBatchMigrationRollsBackPartialWrite(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	cfg := config.Default()
	cfg.Providers["demo"] = config.Provider{ID: "demo", Env: map[string]string{config.AuthTokenVar: "test1", "ANTHROPIC_API_KEY": "test2"}}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	store := &interruptedMigration{SecretStore: secrets.NewFake()}
	useProviderStore(t, store)
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest("PUT", "/api/v1/keychain", strings.NewReader(`{"enabled":true}`)))
	if w.Code != 500 || store.written == "" {
		t.Fatal("expected failure after first write", w.Code)
	}
	if _, err := store.Get(store.written); err == nil {
		t.Error("orphaned credential from failed batch")
	}
	saved, _ := config.Load()
	pr, _ := prefs.Load()
	if pr.KeychainEnabled || saved.Providers["demo"].Env[config.AuthTokenVar] != "test1" {
		t.Fatal("changed stored state")
	}
}
