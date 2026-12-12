//go:build !windows

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/web"
)

func TestDesktopCLIEndpoints(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "my bin")
	t.Setenv("HOME", home)
	t.Setenv("CC_SELECT_INSTALL_DIR", dir)
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(home, "providers.json"))
	t.Setenv("CC_SELECT_SHELL", "zsh")
	withLookPath(t, t.TempDir())

	h := web.HandlerWithCLI(resolveDesktopCLI)
	post := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/"+path, nil))
		return w
	}
	if w := post("shell-integration/install"); w.Code != 503 {
		t.Fatalf("no CLI: %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".zshrc")); !os.IsNotExist(err) {
		t.Fatal("missing CLI wrote rc")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "cc-select")
	script := `#!/bin/sh
case "$1" in
 --version) echo 'cc-select 0.1.4' ;;
 router) echo "$@" > "$HOME/invoked" ;;
 *) exit 7 ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	if w := post("shell-integration/install"); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	body, err := os.ReadFile(filepath.Join(home, ".zshrc"))
	if err != nil || !strings.Contains(string(body), bin) {
		t.Fatalf("bad rc: %s %v", body, err)
	}
	if w := post("router/ensure"); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	invoked, err := os.ReadFile(filepath.Join(home, "invoked"))
	if err != nil || string(invoked) != "router ensure\n" {
		t.Fatalf("router: %q %v", invoked, err)
	}
}
