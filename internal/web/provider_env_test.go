package web

import "testing"

func TestInvalidEnvironmentRejectedWithoutDataLoss(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	body := func(env string) string {
		return `{"id":"p","isolationMode":"full","settings":{"env":` + env + `,"custom":42}}`
	}
	created := providerRequest("POST", "", body(`{"EXTRA":"ok"}`))
	if created.Code != 201 {
		t.Fatal(created.Code)
	}
	for _, env := range []string{`null`, `[]`, `{"EXTRA":5}`, `{"EXTRA":false}`, `{"EXTRA":null}`} {
		if w := providerRequest("PUT", "/p", body(env)); w.Code != 400 {
			t.Errorf("%s returned %d", env, w.Code)
		}
	}
	if got := providerRequest("GET", "/p", ""); got.Body.String() != created.Body.String() {
		t.Error("invalid settings replaced saved data")
	}
}
