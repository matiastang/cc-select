package web

import (
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/secrets"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestFailedRotationKeepsOldBinding(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", d+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", d+"/claude")
	store := secrets.NewFake()
	useProviderStore(t, store)
	service := secrets.ServiceFor("p", config.AuthTokenVar)
	store.Set(service, "old")
	cfg := config.Default()
	cfg.Providers["p"] = config.Provider{ID: "p", Env: map[string]string{"ANTHROPIC_BASE_URL": "https://old.invalid", config.AuthTokenVar: "$keychain:" + service}}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := prefs.Save(&prefs.Prefs{KeychainEnabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d+"/runtime", nil, 0600); err != nil {
		t.Fatal(err)
	}
	body := `{"isolationMode":"proxy","settings":{"env":{"ANTHROPIC_BASE_URL":"https://new.invalid","ANTHROPIC_AUTH_TOKEN":"new"}}}`
	put := func() int {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest("PUT", "/api/v1/providers/p", strings.NewReader(body)))
		return w.Code
	}
	if put() != 500 {
		t.Fatal("expected profile failure")
	}
	if got, _ := store.Get(service); got != "old" {
		t.Fatal("failed edit changed the credential at the old address")
	}
	if err := os.Remove(d + "/runtime"); err != nil {
		t.Fatal(err)
	}
	if put() != 200 {
		t.Fatal("retry failed")
	}
	latest, _ := config.Load()
	env := latest.Providers["p"].Env
	ref := env[config.AuthTokenVar]
	if ref == "$keychain:"+service {
		t.Fatal("rotation reused previous reference")
	}
	if got, _ := store.Get(config.KeychainService(ref)); got != "new" {
		t.Fatal("new binding missing")
	}
	if err := secrets.ValidateReferences("p", env, env); err != nil {
		t.Fatal(err)
	}
}

func useProviderStore(t *testing.T, store secrets.SecretStore) {
	t.Helper()
	orig := providerStore
	providerStore = func() secrets.SecretStore { return store }
	t.Cleanup(func() { providerStore = orig })
}
