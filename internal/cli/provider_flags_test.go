package cli

import (
	"testing"

	"github.com/cc-select/cc-select/internal/config"
)

func TestAddFlagPrecedence(t *testing.T) {
	setTempCfg(t)
	for _, tc := range []struct {
		name, preset, url, model, token string
		extra                           []string
	}{
		{"preset", "deepseek", "https://field.invalid", "field-model", "field-key", nil},
		{"custom", "custom", "https://field.invalid", "field-model", "field-key", nil},
		{"dedicated", "deepseek", "https://flag.invalid", "flag-model", "flag-key", []string{
			"--base-url", "https://flag.invalid", "--model", "flag-model", "--api-key", "flag-key",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"add", tc.name, "--preset", tc.preset, "--mode", "full",
				"--field", "ANTHROPIC_BASE_URL=https://field.invalid",
				"--field", "ANTHROPIC_MODEL=field-model",
				"--field", "ANTHROPIC_AUTH_TOKEN=field-key"}
			if _, _, err := execRoot(t, "unused\n", append(args, tc.extra...)...); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.Load()
			if err != nil {
				t.Fatal(err)
			}
			env := cfg.Providers[tc.name].Env
			if env["ANTHROPIC_BASE_URL"] != tc.url || env["ANTHROPIC_MODEL"] != tc.model || env["ANTHROPIC_AUTH_TOKEN"] != tc.token {
				t.Errorf("unexpected saved fields: %v", env)
			}
		})
	}
}
