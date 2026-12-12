package profile

import (
	"os"
	"testing"
)

func TestLegacyMigrationFailurePreservesSource(t *testing.T) {
	setTempRoot(t)
	setTempClaudeHome(t)
	dir, err := Ensure("demo", map[string]string{"K": "old"})
	if err != nil {
		t.Fatal(err)
	}
	original := readProfileSettings(t, dir)
	writeProvidersJSON(t, "{")
	if _, _, err = SyncProxy("demo", "http://127.0.0.1:48270"); err == nil || readProfileSettings(t, dir) != original {
		t.Error("overwrote legacy settings when config unavailable")
	}
	writeProvidersJSON(t, `{"providers":{"demo":{"id":"demo"}}}`)
	path, _ := Path("demo")
	if err = os.WriteFile(path, []byte("{invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = SyncProxy("demo", "http://127.0.0.1:48270"); err == nil || readProfileSettings(t, dir) != "{invalid" {
		t.Error("overwrote invalid legacy file")
	}
}
