package web

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemotePresetsPreservesUnreadablePrefs(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(dir, "providers.json"))
	path := filepath.Join(dir, "prefs.json")
	const damaged = `{"keychainEnabled":true,`
	if err := os.WriteFile(path, []byte(damaged), 0600); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest("PUT", "/api/v1/remote-presets", strings.NewReader(`{"enabled":false}`)))
	if rec.Code != 500 {
		t.Errorf("expected storage error; got %d", rec.Code)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != damaged {
		t.Errorf("damaged preferences overwritten: %v", err)
	}
}
