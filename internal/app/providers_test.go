package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/cc-select/cc-select/internal/secrets"
)

func TestPublishFailureRestoresSettingsAndSecret(t *testing.T) {
	d := t.TempDir()
	// A directory at the destination fails rename even for privileged test users.
	t.Setenv("CC_SELECT_CONFIG", d+"/providers.json")
	if err := os.Mkdir(d+"/providers.json", 0700); err != nil {
		t.Fatal(err)
	}
	store := &trackedStore{SecretStore: secrets.NewFake()}
	old := profile.SecretGetter
	profile.SecretGetter = store.Get
	defer func() { profile.SecretGetter = old }()
	a := &App{Config: config.Default(), Prefs: &prefs.Prefs{KeychainEnabled: true}, Secrets: store}
	p := config.Provider{ID: "demo", IsolationMode: prefs.ModeFull, Env: map[string]string{config.AuthTokenVar: "new"}}
	raw := []byte(`{"permissions":{"allow":["Read"]}}`)
	for _, existing := range []bool{false, true} {
		if existing {
			a.Config.Providers[p.ID] = config.Provider{ID: p.ID, Name: "original"}
			if _, err := profile.EnsureRaw(p.ID, raw); err != nil {
				t.Fatal(err)
			}
		}
		if err := a.SaveProvider(p, raw); err == nil {
			t.Fatal("unexpected publication")
		}
		dir, _ := profile.Dir(p.ID)
		got, err := os.ReadFile(filepath.Join(dir, "settings.json"))
		if existing && (string(got) != string(raw)+"\n" || a.Config.Providers[p.ID].Name != "original") {
			t.Error("existing record changed")
		}
		if !existing && (!os.IsNotExist(err) || a.Config.HasID(p.ID)) {
			t.Error("partial create")
		}
		if _, err := store.Get(store.last); store.last == "" || err == nil {
			t.Fatal("staged credential not rolled back")
		}
	}
	if err := a.DeleteProvider(p.ID); err == nil || !a.Config.HasID(p.ID) {
		t.Error("failed delete lost provider")
	}
	if err := a.DeleteProvider("missing"); err == nil {
		t.Error("deleted missing provider")
	}
}

type trackedStore struct {
	secrets.SecretStore
	last string
}

func (s *trackedStore) Set(k, v string) error { s.last = k; return s.SecretStore.Set(k, v) }

func TestPublishThenDelete(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	a.Prefs.KeychainEnabled = true
	a.Secrets = secrets.NewFake()
	p := config.Provider{ID: "p", IsolationMode: prefs.ModeProxy, Env: map[string]string{config.AuthTokenVar: "test"}}
	if err := a.SaveProvider(p, nil); err != nil {
		t.Fatal(err)
	}
	service := config.KeychainService(a.Config.Providers[p.ID].Env[config.AuthTokenVar])
	if value, _ := a.Secrets.Get(service); value != "test" {
		t.Fatal("credential missing")
	}
	if err := a.DeleteProvider(p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Secrets.Get(service); err == nil {
		t.Error("orphaned credential")
	}
}

func TestFullCleanupFailureLeavesRuntimeUntouched(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(t.TempDir(), "providers.json"))
	t.Setenv("CC_SELECT_CLAUDE_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	store := secrets.NewFake()
	a.Secrets = store
	a.Prefs.KeychainEnabled = true
	old := profile.SecretGetter
	profile.SecretGetter = store.Get
	defer func() { profile.SecretGetter = old }()
	for _, exists := range []bool{false, true} {
		p := config.Provider{ID: "demo", IsolationMode: prefs.ModeFull, Env: map[string]string{config.AuthTokenVar: "replacement"}}
		if exists {
			if _, err := profile.EnsureRaw(p.ID, []byte(`{"env":{"ANTHROPIC_AUTH_TOKEN":"original"}}`)); err != nil {
				t.Fatal(err)
			}
		}
		before, err := profile.ReadRaw(p.ID)
		if err != nil {
			t.Fatal(err)
		}
		if err = a.SaveProvider(p, nil); err == nil {
			t.Fatal("expected failure resolving the directory of shared links")
		}
		after, err := profile.ReadRaw(p.ID)
		if err != nil || string(after) != string(before) {
			t.Errorf("failed save changed runtime settings, existing=%v", exists)
		}
	}
}
