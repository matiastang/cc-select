//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Exercise command execution and exit handling offline using deterministic tool output.
func TestLinterProcessFailure(t *testing.T) {
	d := t.TempDir()
	t.Chdir(d)
	t.Setenv("PATH", d)
	if err := os.MkdirAll(frontendDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("quality-baseline.json", []byte(`{"version":1,"fileLines":{"go-max":1000},"findings":{},"counters":{},"coverage":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"node", "go"} {
		if err := os.WriteFile(filepath.Join(d, name), []byte("#!/bin/sh\nprintf '%s\\n' \"$RESULT\"\nexit \"$STATUS\"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		run            gateFunc
		status, result string
		want           int
	}{
		{runGolangciGate, "0", "0 issues.", 0},
		{runGolangciGate, "1", "p.go:5:1: bad (unused)", 1},
		{runGolangciGate, "1", "unrecognized output", 2},
		{runGolangciGate, "2", "tool failure", 2},
		{runESLintGate, "0", "[]", 0},
		{runESLintGate, "1", `[{"filePath":"src/a.ts","messages":[{"ruleId":"complexity","severity":2}]}]`, 1},
		{runESLintGate, "1", "[]", 2},
		{runESLintGate, "1", "malformed", 2},
		{runESLintGate, "2", "tool failure", 2},
		{runGovulnGate, "0", "No vulnerabilities found.", 0},
		{runGovulnGate, "0", "Your code is affected by 2 vulnerabilities.", 1},
		{runGovulnGate, "0", "unrecognized output", 2},
		{runGovulnGate, "2", "tool failure", 2},
	} {
		t.Setenv("RESULT", tc.result)
		t.Setenv("STATUS", tc.status)
		checkExit(t, tc.run, tc.want)
	}
}
