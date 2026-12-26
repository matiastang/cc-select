package web

import (
	"strings"
	"testing"
)

func TestProbeIDAndProbeActionCoexist(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	const body = `{"id":"probe","settings":{}}`
	if w := providerRequest("POST", "", body); w.Code != 201 {
		t.Fatal(w.Code)
	}
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		w := providerRequest(method, "/probe", body)
		if w.Code < 200 || w.Code >= 300 {
			t.Errorf("%s returned %d", method, w.Code)
		}
	}
	if w := providerRequest("POST", "/probe", `{"env":{}}`); w.Code != 400 || !strings.Contains(w.Body.String(), "missing_auth") {
		t.Error("POST did not reach the probe handler")
	}
}
