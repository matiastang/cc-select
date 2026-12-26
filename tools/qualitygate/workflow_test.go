package main

import (
	"os"
	"strings"
	"testing"
)

func TestCIEnforcesCoverage(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)
	for _, cmd := range []string{
		"cd internal/frontend && npm run coverage",
		"-coverprofile=coverage-tools.out ./tools/qualitygate",
		"-coverprofile=coverage-desktop.out ./desktop",
		"--metric tools-statements-min --input coverage-tools.out",
		"--metric desktop-statements-min --input coverage-desktop.out",
		"--metric go-statements-min --input bin/coverage-go.out",
	} {
		if !strings.Contains(workflow, cmd) {
			t.Errorf("missing CI coverage step %s", cmd)
		}
	}
}
