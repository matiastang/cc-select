package profile

import (
	"strings"
	"testing"
)

func TestFullPreservesSettings(t *testing.T) {
	setTempRoot(t)
	setTempClaudeHome(t)
	for _, body := range []string{`{"permissions":{"allow":["Read"]},"model":"custom","env":{"K":"old"}}`, `{bad`, `null`} {
		dir, err := EnsureRaw("demo", []byte(body))
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			_, err = Ensure("demo", map[string]string{"K": "new"})
			raw := readProfileSettings(t, dir)
			if strings.Contains(body, "Read") {
				if err != nil || !strings.Contains(raw, "Read") || !strings.Contains(raw, "custom") || !strings.Contains(raw, "new") {
					t.Errorf("lost settings %v %s", err, raw)
				}
			} else if err == nil || strings.TrimSpace(raw) != body {
				t.Errorf("invalid settings overwritten %s", raw)
			}
		}
	}
}
