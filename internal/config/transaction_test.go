package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/prefs"
)

func TestReloadForMergesIndependentChangesAndRejectsStaleEdits(t *testing.T) {
	path, cleanup := setTempConfig(t)
	defer cleanup()
	base := Default()
	base.Providers["a"] = Provider{ID: "a", Name: "original"}
	if err := Save(base); err != nil {
		t.Fatal(err)
	}
	stale, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := Lock()
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	base.Providers["b"] = Provider{ID: "b"}
	if err := Save(base); err != nil {
		t.Fatal(err)
	}
	if err := stale.ReloadFor("a"); err != nil || !stale.HasID("B") || stale.HasID("unrelated") {
		t.Fatalf("unrelated change missing after reload: %v", err)
	}
	for _, id := range []string{"B", "a"} {
		if id == "a" {
			delete(base.Providers, id)
			if err := Save(base); err != nil {
				t.Fatal(err)
			}
		}
		if err := stale.ReloadFor(id); err == nil {
			t.Errorf("accepted conflicting change to %q", id)
		}
	}
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := stale.ReloadFor("a"); err == nil || stale.Providers["a"].Name != "original" {
		t.Fatalf("failed reload changed the draft: %v %v", stale, err)
	}
}

func TestUpdatePrefsConcurrentIndependentFields(t *testing.T) {
	_, cleanup := setTempConfig(t)
	defer cleanup()
	changes := []func(*prefs.Prefs){
		func(p *prefs.Prefs) { p.Language = "zh" },
		func(p *prefs.Prefs) { p.IsolationMode = prefs.ModeFull },
		func(p *prefs.Prefs) { p.KeychainEnabled = true },
		func(p *prefs.Prefs) { p.Desktop = &prefs.DesktopPrefs{AutoStart: true} },
	}
	start := make(chan struct{})
	errs := make(chan error, len(changes))
	for _, change := range changes {
		go func() { <-start; errs <- UpdatePrefs(change) }()
	}
	close(start)
	for range changes {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
	got, err := prefs.Load()
	if err != nil || got.Language != "zh" || got.IsolationMode != prefs.ModeFull || !got.KeychainEnabled || !got.LoadDesktop().AutoStart {
		t.Fatalf("concurrent preference updates lost: %+v %v", got, err)
	}
}

func TestUpdatePrefsDoesNotRunOnInvalidInput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(dir, "providers.json"))
	path := filepath.Join(dir, "prefs.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := UpdatePrefs(func(*prefs.Prefs) { t.Fatal("mutated invalid preferences") }); err == nil {
		t.Error("accepted corrupt preferences")
	}
	if body, err := os.ReadFile(path); err != nil || string(body) != "{" {
		t.Fatalf("changed invalid input: %s %v", body, err)
	}
}

func TestConfigPathDefaultsAndMissingHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", "")
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	if got := mustConfigPath(t); got != filepath.Join(dir, ".cc-select", "providers.json") {
		t.Fatalf("default path: %q", got)
	}
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if _, err := Load(); err == nil {
		t.Error("accepted missing home on load")
	}
	if err := Save(Default()); err == nil {
		t.Error("accepted missing home on save")
	}
	if err := UpdatePrefs(func(*prefs.Prefs) { t.Fatal("mutation ran without lock") }); err == nil {
		t.Error("accepted missing home on lock")
	}
}

func TestConfigRejectsInvalidFilesAndCleansTemporaryWrites(t *testing.T) {
	path, cleanup := setTempConfig(t)
	defer cleanup()
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Error("read a directory as a file")
	}
	if err := Save(Default()); err == nil {
		t.Error("replaced a directory with a file")
	}
	if entries, err := os.ReadDir(filepath.Dir(path)); err != nil || len(entries) != 1 || entries[0].Name() != "providers.json" {
		t.Fatalf("unexpected files: %v %v", entries, err)
	}
	blocked := filepath.Join(path, "blocker")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(blocked, "providers.json"))
	if err := Save(Default()); err == nil {
		t.Error("accepted file as parent")
	}
}

func TestLoadInitializesMissingMapAndRejectsUnsafeID(t *testing.T) {
	path, cleanup := setTempConfig(t)
	defer cleanup()
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if cfg, err := Load(); err != nil || cfg.Providers == nil {
		t.Fatalf("missing map: %+v %v", cfg, err)
	}
	if err := os.WriteFile(path, []byte(`{"providers":{"..":{}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Error("accepted parent directory as id")
	}
}

func TestProviderDisplayNameFallback(t *testing.T) {
	for _, tc := range []struct {
		p    Provider
		want string
	}{
		{Provider{ID: "demo"}, "demo"},
		{Provider{ID: "demo", Name: "Custom"}, "Custom"},
		{Provider{ID: OfficialProviderID, Name: "ignored"}, i18n.T("errors.provider.officialBuiltin")},
	} {
		if got := tc.p.DisplayName(); got != tc.want {
			t.Errorf("display name %q, want %q", got, tc.want)
		}
	}
}
