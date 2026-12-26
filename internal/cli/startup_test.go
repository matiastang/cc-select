package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/version"
)

func TestCorruptPrefsDoNotBlockHelpOrVersion(t *testing.T) {
	setTempCfg(t)
	path := filepath.Join(filepath.Dir(os.Getenv("CC_SELECT_CONFIG")), "prefs.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ arg, want string }{
		{"help", "cc-select"},
		{"--version", version.Version},
	} {
		var out bytes.Buffer
		rootCmd.SetOut(&out)
		rootCmd.SetArgs([]string{tc.arg})
		if code := Execute(); code != 0 || !strings.Contains(out.String(), tc.want) {
			t.Fatalf("%s: exit %d, output %q", tc.arg, code, out.String())
		}
	}
	if err := rootCmd.Flags().Set("version", "false"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := execRoot(t, "", "mode", "full"); err == nil {
		t.Fatal("mode write must report malformed preferences")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "{" {
		t.Fatalf("preferences changed: %q, %v", data, err)
	}
}
