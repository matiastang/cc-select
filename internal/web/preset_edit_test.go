package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/config"
)

func TestPresetEditUsesSubmittedSnapshot(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", d+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", d+"/claude")
	if err := os.WriteFile(d+"/providers.json", []byte(`{"providers":{"p":{"id":"p","preset":"deepseek"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	body := `{"preset":"deepseek","settings":{"env":{"ANTHROPIC_BASE_URL":"https://saved.invalid","ANTHROPIC_AUTH_TOKEN":"fake","EXTRA":"keep"}}}`
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/api/v1/providers/p", strings.NewReader(body)))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.Providers["p"]
	if len(p.Env) != 3 || p.Env["EXTRA"] != "keep" || p.Env["ANTHROPIC_BASE_URL"] != "https://saved.invalid" || p.PresetID != "deepseek" {
		t.Fatalf("unexpected provider %#v", p)
	}
}
