package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/usage"
)

func TestSavedProxySurvivesRouterAddressChange(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("CC_SELECT_PROXY_ADDR", "127.0.0.1:48001")
	const upstream = "https://example.invalid"
	w := providerRequest("POST", "", `{"id":"p","isolationMode":"proxy","settings":{"env":{"ANTHROPIC_BASE_URL":"`+upstream+`","ANTHROPIC_AUTH_TOKEN":"test-token"}}}`)
	if w.Code != 201 {
		t.Fatal(w.Code)
	}
	t.Setenv("CC_SELECT_PROXY_ADDR", "127.0.0.1:48002")
	for _, path := range []string{"", "/p"} {
		w := providerRequest("GET", path, "")
		if !strings.Contains(w.Body.String(), upstream) {
			t.Errorf("upstream missing for GET providers%s", path)
		}
	}
	var base, token string
	old := usageSelect
	usageSelect = func(string) usage.Adapter { return recordUsageAdapter{base: &base, token: &token} }
	defer func() { usageSelect = old }()
	Handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/v1/usage/p", nil))
	if base != upstream || token != "test-token" {
		t.Error("usage did not use saved upstream")
	}
}
