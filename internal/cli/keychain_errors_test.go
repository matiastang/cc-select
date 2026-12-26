package cli

import (
	"errors"
	"github.com/cc-select/cc-select/internal/app"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/secrets"
	"os"
	"testing"
)

func TestCredentialsFailClosed(t *testing.T) {
	for _, data := range []string{`{"keychainEnabled":true}`, `{`} {
		d := t.TempDir()
		t.Setenv("CC_SELECT_CONFIG", d+"/providers.json")
		a, err := app.New()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(d+"/prefs.json", []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		a.Secrets = deniedStore{secrets.NewFake()}
		err = upsertProvider(a, "demo", addFlags{preset: "custom", apiKey: "fake"}, prefs.ModeFull)
		if err == nil {
			t.Error("expected error for", data)
		}
		if _, statErr := os.Stat(d + "/providers.json"); !os.IsNotExist(statErr) {
			t.Error("unexpected config write")
		}
	}
}

type deniedStore struct{ secrets.SecretStore }

func (deniedStore) Set(string, string) error { return errors.New("locked") }
