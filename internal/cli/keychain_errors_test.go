package cli

import (
	"github.com/cc-select/cc-select/internal/app"
	"github.com/cc-select/cc-select/internal/prefs"
	"os"
	"testing"
)

func TestCredentialsFailClosed(t *testing.T) {
	old := migrateEnvFn
	defer func() { migrateEnvFn = old }()
	migrateEnvFn = func(string, map[string]string) (int, []string) { return 0, []string{"failed entry"} }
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
		err = upsertProvider(a, "demo", addFlags{preset: "custom", apiKey: "fake"}, prefs.ModeFull)
		if err == nil {
			t.Error("expected error for", data)
		}
		if _, statErr := os.Stat(d + "/providers.json"); !os.IsNotExist(statErr) {
			t.Error("unexpected config write")
		}
	}
}
