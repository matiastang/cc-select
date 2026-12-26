package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/prefs"
)

func TestInvalidPreferenceBodyLeavesExistingChoices(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	if err := prefs.Save(&prefs.Prefs{KeychainEnabled: true, IsolationMode: prefs.ModeFull}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, body string }{
		{"keychain", "{}"}, {"keychain", `{"enabled":null}`}, {"keychain", `{"enabled":false}{}`},
		{"mode", `{"isolationMode":"proxy"}[]`}, {"language", `{"language":"en"}garbage`},
	} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest("PUT", "/api/v1/"+tc.path, strings.NewReader(tc.body)))
		if w.Code != 400 {
			t.Errorf("%s %s returned %d", tc.path, tc.body, w.Code)
		}
	}
	pr, err := prefs.Load()
	if err != nil || !pr.KeychainEnabled || pr.IsolationMode != prefs.ModeFull || pr.Language != "" {
		t.Error("preferences changed")
	}
}
