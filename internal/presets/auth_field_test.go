package presets

import (
	"slices"
	"testing"
)

func TestBuildEnvRespectsAuthOverride(t *testing.T) {
	for _, tc := range []struct{ preset, old, target string }{
		{"deepseek", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"},
		{"aws-bedrock-apikey", "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"},
	} {
		t.Run(tc.preset, func(t *testing.T) {
			before, _ := ByID(tc.preset)
			args := map[string]string{"_auth_field": tc.target, "AWS_REGION": "region", "_api_format": "anthropic", tc.old: "stale"}
			env, missing, err := BuildEnv(tc.preset, "fake", args)
			if err != nil || len(missing) != 0 || env[tc.target] != "fake" || env[tc.old] != "" || env["_auth_field"] != "" || env["_api_format"] != "" {
				t.Fatalf("%+v %+v %v", env, missing, err)
			}
			_, missing, err = BuildEnv(tc.preset, "", args)
			if err != nil || !slices.Equal(missing, []string{tc.target}) {
				t.Fatalf("%v %v", missing, err)
			}
			if !slices.Contains(before.RequiredVars, tc.old) {
				t.Fatal("mutated shared preset")
			}
		})
	}
	if _, _, err := BuildEnv("deepseek", "fake", map[string]string{"_auth_field": "BAD"}); err == nil {
		t.Fatal("expected invalid field error")
	}
}
