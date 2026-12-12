package profile

import (
	"errors"
	"testing"

	"github.com/cc-select/cc-select/internal/prefs"
)

func TestUnavailableKeychainPreservesRuntimeSettings(t *testing.T) {
	setTempRoot(t)
	setTempClaudeHome(t)
	dir, err := Ensure("demo", map[string]string{"ANTHROPIC_AUTH_TOKEN": "previous"})
	if err != nil {
		t.Fatal(err)
	}
	before := readProfileSettings(t, dir)
	original := SecretGetter
	t.Cleanup(func() { SecretGetter = original })
	SecretGetter = func(string) (string, error) { return "", errors.New("denied") }
	env := map[string]string{"ANTHROPIC_AUTH_TOKEN": "$keychain:cc-select:demo:ANTHROPIC_AUTH_TOKEN"}
	for _, mode := range []prefs.Mode{prefs.ModeFull, prefs.ModeSettingsOnly} {
		if _, _, err = Sync("demo", env, mode); err == nil {
			t.Errorf("%s: expected credential error", mode)
		}
	}
	if after := readProfileSettings(t, dir); after != before {
		t.Error("runtime settings were replaced")
	}
}
