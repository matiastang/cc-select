package cli

import (
	"github.com/cc-select/cc-select/internal/profile"
	"os"
	"testing"
)

func TestUnsupportedShellDoesNotChangeProfile(t *testing.T) {
	setTempCfg(t)
	writeProvidersWithModels(t)
	stub := stubEnsure(t, "127.0.0.1:48270", nil)
	for _, mode := range []string{"full", "proxy"} {
		if _, _, err := execRoot(t, "", "use", "glm", "--mode", mode, "--shell", "unsupported"); err == nil {
			t.Fatalf("%s: expected error", mode)
		}
	}
	path, err := profile.Path("glm")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("profile changed: %v", err)
	}
	if *stub != 0 {
		t.Errorf("router started %d times", *stub)
	}
}
