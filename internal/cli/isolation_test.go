package cli

import (
	"encoding/json"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/routes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func emittedDir(t *testing.T, out string) string {
	t.Helper()
	_, tail, ok := strings.Cut(out, "export CLAUDE_CONFIG_DIR='")
	if !ok {
		t.Fatalf("no profile: %s", out)
	}
	dir, _, _ := strings.Cut(tail, "'")
	return dir
}
func emittedEnv(t *testing.T, out string) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(emittedDir(t, out), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var obj struct{ Env map[string]string }
	if err = json.Unmarshal(b, &obj); err != nil {
		t.Fatal(err)
	}
	return obj.Env
}
func TestIndependentLaunchProfiles(t *testing.T) {
	setTempCfg(t)
	writeProvidersWithModels(t)
	stubEnsure(t, "127.0.0.1:48270", nil)
	launch := func(mode string) string {
		out, _, err := execRoot(t, "", "use", "glm", "--mode", mode, "--shell", "zsh")
		if err != nil {
			t.Fatal(err)
		}
		return emittedDir(t, out)
	}
	full := launch("full")
	shared := launch("settings-only")
	first, _ := routes.NewTID()
	second, _ := routes.NewTID()
	t.Setenv(config.TerminalIDVar, first)
	a := launch("proxy")
	t.Setenv(config.TerminalIDVar, second)
	b := launch("proxy")
	seen := map[string]bool{}
	for _, dir := range []string{a, b, full, shared} {
		if seen[dir] {
			t.Fatalf("shared settings: %s", dir)
		}
		seen[dir] = true
	}
	t.Setenv("CLAUDE_CONFIG_DIR", b)
	read := func(dir string) string {
		data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	snap := read(b)
	if _, _, err := execRoot(t, "", "route", "switch", "minimax", "--tid", first); err != nil {
		t.Fatal(err)
	}
	if read(b) != snap {
		t.Fatal("foreign tid changed current picker")
	}
	if _, _, err := execRoot(t, "", "route", "switch", "minimax"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(b), "mm-m2.7") || read(a) != snap {
		t.Fatal("local switch affected another terminal")
	}
}
