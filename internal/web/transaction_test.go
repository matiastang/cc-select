package web

import (
	"github.com/cc-select/cc-select/internal/config"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateRetriesAfterProfileFailure(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(d, "providers.json"))
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	blocked := filepath.Join(d, "profiles")
	if err := os.WriteFile(blocked, []byte("blocked"), 0600); err != nil {
		t.Fatal(err)
	}
	post := func() int {
		r := httptest.NewRequest("POST", "/api/v1/providers", strings.NewReader(`{"id":"demo","isolationMode":"full","settings":{"env":{"K":"v"}}}`))
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, r)
		return w.Code
	}
	if code := post(); code != 500 {
		t.Fatalf("got %d", code)
	}
	cfg, err := config.Load()
	if err != nil || cfg.HasID("demo") {
		t.Errorf("partial save: %v", err)
	}
	if err = os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
	if code := post(); code != 201 {
		t.Errorf("retry %d", code)
	}
}
