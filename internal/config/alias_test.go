package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConflictingIDs(t *testing.T) {
	p := filepath.Join(t.TempDir(), "providers.json")
	t.Setenv("CC_SELECT_CONFIG", p)
	for _, id := range []string{"foo.", "CON", "aux.json", "com1"} {
		if ValidateID(id) == nil {
			t.Errorf("accepted %s", id)
		}
	}
	for _, body := range []string{`{"providers":{"a":{"id":"a"},"A":{"id":"A"}}}`, `{"providers":{"a":{"id":"b"}}}`} {
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(); err == nil {
			t.Error("accepted ambiguous ID")
		}
	}
}
