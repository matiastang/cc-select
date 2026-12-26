package profile

import (
	"errors"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/secrets"
	"github.com/zalando/go-keyring"
	"os"
	"testing"
)

func TestLegacyMigrationFailurePreservesSource(t *testing.T) {
	setTempRoot(t)
	setTempClaudeHome(t)
	dir, err := Ensure("demo", map[string]string{"K": "old"})
	if err != nil {
		t.Fatal(err)
	}
	original := readProfileSettings(t, dir)
	writeProvidersJSON(t, "{")
	if _, _, err = SyncProxy("demo", "http://127.0.0.1:48270"); err == nil || readProfileSettings(t, dir) != original {
		t.Error("overwrote legacy settings when config unavailable")
	}
	writeProvidersJSON(t, `{"providers":{"demo":{"id":"demo"}}}`)
	path, _ := Path("demo")
	if err = os.WriteFile(path, []byte("{invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = SyncProxy("demo", "http://127.0.0.1:48270"); err == nil || readProfileSettings(t, dir) != "{invalid" {
		t.Error("overwrote invalid legacy file")
	}
}

func TestLegacyProxyHonorsKeychain(t *testing.T) {
	for _, tc := range []string{"locked", "corrupt", "enabled"} {
		t.Run(tc, func(t *testing.T) {
			d := setTempRoot(t)
			setTempClaudeHome(t)
			keyring.MockInit()
			if tc == "locked" {
				keyring.MockInitWithError(errors.New("locked"))
			}
			pr := `{"keychainEnabled":true}`
			if tc == "corrupt" {
				pr = "{"
			}
			if err := os.WriteFile(d+"/prefs.json", []byte(pr), 0600); err != nil {
				t.Fatal(err)
			}
			writeProvidersJSON(t, `{"providers":{"demo":{"id":"demo"}}}`)
			dir, err := Ensure("demo", map[string]string{config.AuthTokenVar: "legacy-value"})
			if err != nil {
				t.Fatal(err)
			}
			original := readProfileSettings(t, dir)
			_, _, err = SyncProxy("demo", "http://127.0.0.1:48270")
			if readProfileSettings(t, dir) != original {
				t.Fatal("source changed")
			}
			cfg, _ := config.Load()
			ref := cfg.Providers["demo"].Env[config.AuthTokenVar]
			if tc != "enabled" {
				if err == nil || ref != "" {
					t.Fatal("migration did not fail closed")
				}
				return
			}
			if err != nil || !config.IsKeychainPlaceholder(ref) {
				t.Fatal("legacy credential persisted as plaintext", err)
			}
			if got, err := secrets.New().Get(config.KeychainService(ref)); err != nil || got != "legacy-value" {
				t.Fatal("invalid reference")
			}
		})
	}
}
