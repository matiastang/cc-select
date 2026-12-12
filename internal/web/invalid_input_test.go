package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutesNonPositiveAge(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	for _, duration := range []string{"0s", "-1h", "not-time"} {
		t.Run(duration, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/routes?olderThan="+duration, nil))
			if rec.Code != http.StatusBadRequest {
				t.Fatal(rec.Code)
			}
		})
	}
}
func TestPresetWithoutOptionalOverrides(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", d+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", d+"/claude")
	rec := httptest.NewRecorder()
	body := `{"id":"ds","preset":"deepseek","apiKey":"fake","apiFormat":"anthropic","authField":"ANTHROPIC_API_KEY"}`
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/providers", strings.NewReader(body)))
	if rec.Code != http.StatusCreated {
		t.Fatal(rec.Code, rec.Body.String())
	}
}
