package cli

import "testing"

func TestAddRejectsAlias(t *testing.T) {
	setTempCfg(t)
	for i, id := range []string{"demo", "DEMO"} {
		_, _, err := execRoot(t, "", "add", id, "--preset", "custom", "--base-url", "https://demo.invalid", "--model", "m", "--api-key", "fake")
		if (err == nil) != (i == 0) {
			t.Fatalf("add %s: %v", id, err)
		}
	}
}
