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

func TestEditKeepsPresetFieldsDeleted(t *testing.T) {
	setTempCfg(t)
	if _, _, err := execRoot(t, "", "add", "demo", "--preset", "deepseek", "--mode", "full", "--api-key", "saved"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"edit", "demo", "--remove-field", "ANTHROPIC_DEFAULT_SONNET_MODEL", "--remove-field", "ANTHROPIC_MODEL"},
		{"edit", "demo", "--name", "renamed"},
	} {
		if _, _, err := execRoot(t, "", args...); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load()
		if err != nil {
			t.Fatal(err)
		}
		env := cfg.Providers["demo"].Env
		for _, field := range []string{"ANTHROPIC_DEFAULT_SONNET_MODEL", "ANTHROPIC_MODEL"} {
			if _, ok := env[field]; ok {
				t.Errorf("%v restored %s", args, field)
			}
		}
		if env["ANTHROPIC_AUTH_TOKEN"] != "saved" || env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] == "" {
			t.Fatal("unrelated fields lost")
		}
	}
}

func TestEditRequiresFreshCredentialForNewTarget(t *testing.T) {
	for _, args := range [][]string{
		{"--base-url", "https://other.invalid"},
		{"--field", "ANTHROPIC_BASE_URL=https://other.invalid"},
		{"--add-field", "ANTHROPIC_BASE_URL=https://other.invalid"},
		{"--auth-field", "ANTHROPIC_API_KEY"},
		{"--preset", "zhipu-glm"},
	} {
		t.Run(args[0], func(t *testing.T) {
			setTempCfg(t)
			if _, _, err := execRoot(t, "", "add", "demo", "--preset", "deepseek", "--api-key", "saved", "--mode", "full"); err != nil {
				t.Fatal(err)
			}
			edit := append([]string{"edit", "demo"}, args...)
			if _, _, err := execRoot(t, "", edit...); err == nil {
				t.Errorf("reused previous key for %v", args)
			}
			cfg, err := config.Load()
			if err != nil {
				t.Fatal(err)
			}
			if env := cfg.Providers["demo"].Env; env["ANTHROPIC_AUTH_TOKEN"] != "saved" || env["ANTHROPIC_BASE_URL"] != "https://api.deepseek.com/anthropic" {
				t.Error("original configuration changed after rejection")
			}
			if _, _, err := execRoot(t, "", append(edit, "--api-key", "confirmed")...); err != nil {
				t.Fatal(err)
			}
			cfg, err = config.Load()
			if err != nil {
				t.Fatal(err)
			}
			env := cfg.Providers["demo"].Env
			if args[0] == "--auth-field" {
				if env["ANTHROPIC_API_KEY"] != "confirmed" || env["ANTHROPIC_AUTH_TOKEN"] != "" {
					t.Errorf("wrong credential field: %v", env)
				}
			} else if env["ANTHROPIC_AUTH_TOKEN"] != "confirmed" || env["ANTHROPIC_BASE_URL"] == "https://api.deepseek.com/anthropic" {
				t.Errorf("new target was not saved: %v", env)
			}
		})
	}
}

func TestEditDoesNotCreateMissingURLOrRestoreRequiredFields(t *testing.T) {
	setTempCfg(t)
	cfg := config.Default()
	cfg.Providers["demo"] = config.Provider{ID: "demo", PresetID: "custom", Env: map[string]string{"ANTHROPIC_AUTH_TOKEN": "saved"}}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if _, _, err := execRoot(t, "", "edit", "demo", "--name", "new"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Providers["demo"].Env) != 1 {
		t.Errorf("unexpected extra fields: %v", cfg.Providers["demo"].Env)
	}
	_, _, err = execRoot(t, "", "edit", "demo", "--preset", "deepseek", "--api-key", "replacement", "--remove-field", "ANTHROPIC_AUTH_TOKEN")
	if err == nil {
		t.Error("removed required credential on preset switch")
	}
}
