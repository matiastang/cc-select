package web

import (
	"encoding/json"
	"testing"
)

func TestProviderWriteUsesRouteIdentity(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	const body = `{"id":"demo","isolationMode":"full","settings":{"env":{"EXTRA":"a"}}}`
	if providerRequest("POST", "", body).Code != 201 {
		t.Fatal("create")
	}
	if providerRequest("POST", "", body).Code != 409 {
		t.Fatal("duplicate")
	}
	if providerRequest("PUT", "/absent", body).Code != 404 {
		t.Fatal("PUT should not create")
	}
	w := providerRequest("PUT", "/demo", `{"id":"another","settings":{"env":{"EXTRA":"b"}}}`)
	var got providerDetailDTO
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.ID != "demo" || got.Name != "demo" {
		t.Errorf("update returned wrong identity, status %d", w.Code)
	}
	if providerRequest("GET", "/another", "").Code != 404 {
		t.Error("unexpected provider created")
	}
}
