package web

import (
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/cc-select/cc-select/internal/secrets"
)

func TestEditorUsesSavedReferenceAcrossModes(t *testing.T) {
	for _, mode := range []string{"full", "settings-only", "proxy"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
			t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
			store := secrets.NewFake()
			useProviderStore(t, store)
			old := profile.SecretGetter
			profile.SecretGetter = store.Get
			defer func() { profile.SecretGetter = old }()
			if err := prefs.Save(&prefs.Prefs{KeychainEnabled: true}); err != nil {
				t.Fatal(err)
			}
			body := `{"id":"demo","isolationMode":"` + mode + `","settings":{"env":{"ANTHROPIC_BASE_URL":"https://a.invalid","ANTHROPIC_AUTH_TOKEN":"private-value"}}}`
			created := providerRequest("POST", "", body)
			if created.Code != 201 {
				t.Fatal(created.Code)
			}
			cfg, _ := config.Load()
			ref := cfg.Providers["demo"].Env[config.AuthTokenVar]
			for _, response := range []string{created.Body.String(), providerRequest("GET", "/demo", "").Body.String()} {
				if strings.Contains(response, "private-value") || !strings.Contains(response, ref) {
					t.Error("editor did not preserve saved reference")
				}
			}
			env := map[string]string{config.AuthTokenVar: ref, "ANTHROPIC_BASE_URL": "https://a.invalid"}
			if err := resolveProbeAuth("demo", env); err != nil || env[config.AuthTokenVar] != "private-value" {
				t.Fatal("versioned reference not resolved", err)
			}
			different := strings.ReplaceAll(strings.ReplaceAll(body, "private-value", ref), "a.invalid", "b.invalid")
			if w := providerRequest("PUT", "/demo", different); w.Code < 400 {
				t.Fatal("saved old reference with new target")
			}
		})
	}
}

func TestRevisionCoversMaskedProfileValue(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	store := secrets.NewFake()
	useProviderStore(t, store)
	old := profile.SecretGetter
	profile.SecretGetter = store.Get
	defer func() { profile.SecretGetter = old }()
	if err := prefs.Save(&prefs.Prefs{KeychainEnabled: true}); err != nil {
		t.Fatal(err)
	}
	original := providerRequest("POST", "", `{"id":"demo","isolationMode":"full","settings":{"env":{"ANTHROPIC_AUTH_TOKEN":"original"}}}`)
	if original.Code != 201 {
		t.Fatal(original.Code)
	}
	raw, err := profile.ReadRaw("demo")
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(raw), "original", "manual", 1)
	if _, err = profile.EnsureRaw("demo", []byte(changed)); err != nil {
		t.Fatal(err)
	}
	if w := providerRequest("PUT", "/demo", original.Body.String()); w.Code != 409 {
		t.Errorf("missed change to masked field, status %d", w.Code)
	}
	if got, err := profile.ReadRaw("demo"); err != nil || string(got) != changed {
		t.Error("manual edit overwritten")
	}
}
