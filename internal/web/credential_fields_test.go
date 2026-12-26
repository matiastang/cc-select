package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/profile"
)

func providerRequest(method, id, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(method, "/api/v1/providers"+id, strings.NewReader(body)))
	return w
}
func TestEmptyEnvKeysNeverPublished(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	for _, name := range []string{"", "  "} {
		w := providerRequest("POST", "", `{"id":"demo","settings":{"env":{"`+name+`":"residual"}}}`)
		if w.Code != 400 {
			t.Errorf("invalid field accepted: %d", w.Code)
		}
	}
	_, err := profile.Ensure("demo", map[string]string{"": "residual"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Providers["demo"] = config.Provider{ID: "demo"}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(providerRequest("GET", "", "").Body.String(), "residual") {
		t.Fatal("list included stale unnamed entry")
	}
}
