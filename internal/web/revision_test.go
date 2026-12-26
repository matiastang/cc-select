package web

import (
	"encoding/json"
	"github.com/cc-select/cc-select/internal/profile"
	"strings"
	"testing"
)

func TestRejectStaleProviderSnapshot(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	const base = `{"id":"p","isolationMode":"full","settings":{"env":{"ANTHROPIC_MODEL":"one"}}}`
	if w := providerRequest("POST", "", base); w.Code != 201 {
		t.Fatal(w.Code)
	}
	read := func() string {
		w := providerRequest("GET", "/p", "")
		var detail struct{ Revision string }
		if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
			t.Fatal(err)
		}
		return detail.Revision
	}
	rev := read()
	snapshot := func(r string) string { return `{"revision":"` + r + `",` + base[1:] }
	if w := providerRequest("PUT", "/p", strings.Replace(snapshot(rev), "one", "two", 1)); w.Code != 200 {
		t.Fatal(w.Code)
	}
	next := read()
	if w := providerRequest("PUT", "/p", snapshot(rev)); w.Code != 409 {
		t.Fatalf("outdated update returned %d", w.Code)
	}
	if next == "" || rev == "" || next == rev || read() != next {
		t.Fatal("revision did not track saved data")
	}
	if got, _ := profile.ReadEnv("p"); got["ANTHROPIC_MODEL"] != "two" {
		t.Fatal("model overwritten")
	}
	if _, err := profile.EnsureRaw("p", []byte(`{"permissions":{"allow":["Read"]}}`)); err != nil {
		t.Fatal(err)
	}
	if w := providerRequest("PUT", "/p", snapshot(next)); w.Code != 409 {
		t.Fatal("manual edit overwritten")
	}
	if w := providerRequest("PUT", "/p", base); w.Code != 200 {
		t.Fatal("legacy client failed")
	}
}

func TestRejectUpdateAfterIdenticalRecreation(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", t.TempDir()+"/providers.json")
	t.Setenv("CC_SELECT_CLAUDE_HOME", t.TempDir())
	const body = `{"id":"p","isolationMode":"full","settings":{"env":{"ANTHROPIC_MODEL":"one"}}}`
	first := providerRequest("POST", "", body)
	if first.Code != 201 || providerRequest("DELETE", "/p", "").Code != 204 || providerRequest("POST", "", body).Code != 201 {
		t.Fatal("recreate failed")
	}
	if w := providerRequest("PUT", "/p", first.Body.String()); w.Code != 409 {
		t.Fatalf("stale update after recreation returned %d", w.Code)
	}
}
