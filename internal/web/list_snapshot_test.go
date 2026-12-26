package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/profile"
)

func TestListUsesSnapshotAndFreshProfile(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(t.TempDir(), "providers.json"))
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	p := config.Provider{ID: "demo", ProfileMode: prefs.ModeSettingsOnly}
	// A save changed the active layout on disk after obtaining the list snapshot.
	cfg := config.Default()
	cfg.Providers[p.ID] = config.Provider{ID: p.ID, ProfileMode: prefs.ModeFull}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"initial", "manual"} {
		if _, _, err := profile.Sync(p.ID, map[string]string{"EXTRA": value}, p.ProfileMode); err != nil {
			t.Fatal(err)
		}
		if got := toDTO(p).Env["EXTRA"]; got != value {
			t.Fatalf("list read another layout: got %q, want %q", got, value)
		}
	}
}

func BenchmarkProviderList(b *testing.B) {
	for _, n := range []int{10, 100, 200} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.Setenv("CC_SELECT_CONFIG", filepath.Join(b.TempDir(), "providers.json"))
			cfg := &config.Config{Providers: map[string]config.Provider{}}
			for i := 0; i < n; i++ {
				id := fmt.Sprintf("demo-%d", i)
				env := map[string]string{"ANTHROPIC_BASE_URL": "https://example.invalid", "ANTHROPIC_MODEL": "demo", "ANTHROPIC_AUTH_TOKEN": "fake"}
				cfg.Providers[id] = config.Provider{ID: id, Env: env}
				if _, err := profile.Ensure(id, env); err != nil {
					b.Fatal(err)
				}
			}
			if err := config.Save(cfg); err != nil {
				b.Fatal(err)
			}
			h := Handler()
			r := httptest.NewRequest(http.MethodGet, "/api/v1/providers", nil)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != 200 {
					b.Fatal(w.Code)
				}
			}
		})
	}
}
