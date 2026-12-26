package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type gateFunc func([]string, io.Writer, io.Writer) int

func checkExit(t *testing.T, run gateFunc, want int, args ...string) {
	t.Helper()
	var out, diagnostics bytes.Buffer
	code := run(args, &out, &diagnostics)
	if code != want || want == 2 && diagnostics.Len() == 0 {
		t.Errorf("args=%v code=%d want=%d stdout=%q stderr=%q", args, code, want, out.String(), diagnostics.String())
	}
}

func TestGateReportExitCodes(t *testing.T) {
	dir := t.TempDir()
	report := filepath.Join(dir, "report")
	baseline := filepath.Join(dir, "baseline")
	data := `{"version":1,"findings":{},"counters":{"knip-frontend":{"count":0},"jscpd-go":{"count":1}},"coverage":{"go-statements-min":75},"fileLines":{"go-max":1000}}`
	if err := os.WriteFile(baseline, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		key, input string
		want       int
	}{
		{"jscpd-go", `{"statistics":{"total":{"clones":1}}}`, 0},
		{"jscpd-go", `{"statistics":{}}`, 2},
		{"jscpd-go", `{"statistics":{"total":{"clones":-1}}}`, 2},
		{"jscpd-go", `{"statistics":{"total":{"clones":2}}}`, 1},
		{"knip-frontend", `{"issues":[]}`, 0},
		{"knip-frontend", `{"issues":[{"exports":[{}]}]}`, 1},
		{"knip-frontend", `{}`, 2},
		{"knip-frontend", `{"issues":null}`, 2},
		{"go-statements-min", sampleProfile, 1},
		{"go-statements-min", "mode: atomic\np.go:1.2,1.4 2 12\n", 0},
		{"go-statements-min", "mode: wrong\np.go:1.2,1.4 2 1\n", 2},
		{"go-statements-min", "mode: set\np.go:1.2,1.4 -2 1\n", 2},
		{"go-statements-min", "mode: count\np.go:1.2,1.4 2 -1\n", 2},
	} {
		if err := os.WriteFile(report, []byte(tc.input), 0600); err != nil {
			t.Fatal(err)
		}
		run := runRatchet
		if tc.key == "go-statements-min" {
			run = runCoverageGate
		}
		checkExit(t, run, tc.want, "--baseline", baseline, "--metric", tc.key, "--input", report)
	}
	for _, run := range []gateFunc{runRatchet, runCoverageGate} {
		checkExit(t, run, 2, "--baseline", baseline, "--metric", "unknown")
		checkExit(t, run, 2, "--baseline", report, "--metric", "unknown")
	}
	checkExit(t, runRatchet, 2, "--baseline", baseline)
	checkExit(t, runRatchet, 2, "--baseline", baseline, "--metric", "jscpd-go", "--input", report+".missing")
	checkExit(t, runCoverageGate, 2, "--baseline", baseline, "--input", report+".missing")
}
