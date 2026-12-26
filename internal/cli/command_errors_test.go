package cli

import (
	"bufio"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/routes"
	"github.com/cc-select/cc-select/internal/version"
)

func TestLanguageRoundTripAndStorageErrors(t *testing.T) {
	setTempCfg(t)
	t.Setenv("CC_SELECT_LANGUAGE", "")
	t.Cleanup(func() { i18n.SetLocale(i18n.EN); retranslateCommands(rootCmd) })
	if err := prefs.Save(&prefs.Prefs{KeychainEnabled: true, IsolationMode: prefs.ModeFull}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := execRoot(t, "", "language", "zh_CN.UTF-8"); err != nil {
		t.Fatal(err)
	}
	pr, err := prefs.Load()
	if err != nil || pr.Language != "zh" || !pr.KeychainEnabled || pr.IsolationMode != prefs.ModeFull {
		t.Fatalf("stored: %v %v", pr, err)
	}
	if out, _, err := execRoot(t, "", "language"); err != nil || !strings.Contains(out, "zh") {
		t.Fatalf("current language %q %v", out, err)
	}
	if _, _, err := execRoot(t, "", "language", "unsupported"); err == nil {
		t.Fatal("accepted unsupported language")
	}
	lock := filepath.Join(filepath.Dir(os.Getenv("CC_SELECT_CONFIG")), ".providers.lock")
	if err := os.Rename(lock, lock+".prior"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(lock, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := execRoot(t, "", "language", "en"); err == nil {
		t.Fatal("saved despite invalid lock")
	}
	if pr, err := prefs.Load(); err != nil || pr.Language != "zh" {
		t.Fatal("lost stored language")
	}
}

func TestCLIInvalidParameters(t *testing.T) {
	for _, args := range [][]string{
		{"add", "demo", "--preset", "no-such-preset"},
		{"add", "demo", "--preset", "deepseek", "--mode", "bad"},
		{"add", "demo", "--preset", "deepseek", "--field", "bad"},
		{"add", "demo", "--preset", "deepseek", "--field", " =v", "--api-key", "placeholder"},
		{"add", "demo", "--preset", "deepseek", "--auth-field", "bad"},
		{"add", "demo", "--preset", "custom"},
		{"add", "demo", "--preset", "deepseek"},
		{"route", "prune", "--older-than", "nonsense"},
		{"route", "status", "--tid", "junk"},
		{"init", "--shell", "unsupported"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			setTempCfg(t)
			if _, _, err := execRoot(t, "", args...); err == nil {
				t.Errorf("accepted %v", args)
			}
			if _, err := os.Stat(os.Getenv("CC_SELECT_CONFIG")); !os.IsNotExist(err) {
				t.Fatal("invalid input created provider configuration")
			}
		})
	}
}

func TestPresetChoiceRejectsMalformedNumbers(t *testing.T) {
	setTempCfg(t)
	for _, tc := range []struct{ input, want string }{
		{"", ""}, {"\n", "custom"}, {"1\n", "claude-official"}, {"1abc\n", ""}, {"99999\n", ""}, {"unknown\n", ""},
	} {
		got, err := interactivePresetSelect(bufio.NewReader(strings.NewReader(tc.input)), io.Discard)
		if got != tc.want || (err == nil) != (tc.want != "") {
			t.Errorf("choice %q: got %q %v", tc.input, got, err)
		}
	}
}

func TestUpdateDevBuildSkipsNetwork(t *testing.T) {
	setTempCfg(t)
	old := version.Version
	version.Version = "dev"
	t.Cleanup(func() { version.Version = old; updateCheck = false })
	for _, args := range [][]string{{"update"}, {"update", "--check"}} {
		out, stderr, err := execRoot(t, "", args...)
		if err != nil || out != "" || !strings.Contains(stderr, i18n.T("errors.update.devBuild")) {
			t.Errorf("%v: out=%q err=%q %v", args, out, stderr, err)
		}
	}
}

func TestRouterCommandsRejectInvalidAddress(t *testing.T) {
	setTempCfg(t)
	t.Setenv("CC_SELECT_PROXY_ADDR", "invalid")
	t.Cleanup(func() { routerForegroundFlag = false })
	for _, args := range [][]string{{"router", "ensure"}, {"router", "serve"}, {"router", "serve", "--foreground"}} {
		if _, _, err := execRoot(t, "", args...); err == nil {
			t.Errorf("accepted invalid router address for %v", args)
		}
	}
}

type offlineRelease string

func (response offlineRelease) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(string(response))),
		Header:     make(http.Header),
		Request:    req,
	}, nil
}

func TestUpdateCheckOfflineResponses(t *testing.T) {
	setTempCfg(t)
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GH_TOKEN", "")
	oldVersion, transport := version.Version, http.DefaultTransport
	version.Version = "1.0.0"
	t.Cleanup(func() {
		version.Version = oldVersion
		http.DefaultTransport = transport
		updateCheck = false
	})
	for _, tc := range []struct{ body, want string }{
		{`{"tag_name":"v1.0.0"}`, "up to date"},
		{`{"tag_name":"v2.0.0"}`, "Update available"},
		{"broken", ""},
	} {
		http.DefaultTransport = offlineRelease(tc.body)
		out, stderr, err := execRoot(t, "", "update", "--check")
		if (err != nil) != (tc.want == "") || !strings.Contains(out, tc.want) {
			t.Errorf("body %q: %s %v", tc.body, out, err)
		}
		if strings.Contains(out, "2.0.0") && !strings.Contains(stderr, "no release asset") {
			t.Error("missing platform warning")
		}
	}
}

func TestRouteReadAndWriteErrors(t *testing.T) {
	setTempCfg(t)
	if out, _, err := execRoot(t, "", "route", "list"); err != nil || !strings.Contains(out, i18n.T("cli.route.listEmpty")) {
		t.Fatalf("empty list %q %v", out, err)
	}
	path, err := routes.Path()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeProviders(t)
	tid, err := routes.NewTID()
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"route", "list"}, {"route", "prune"}, {"route", "switch", "--tid", tid, "glm"}} {
		if _, _, err := execRoot(t, "", args...); err == nil {
			t.Errorf("accepted malformed routes: %v", args)
		}
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "{" {
		t.Fatalf("routes changed: %s %v", data, err)
	}
}

func TestInitPowerShellInstructions(t *testing.T) {
	setTempCfg(t)
	out, stderr, err := execRoot(t, "", "init", "--shell", "powershell")
	if err != nil || out == "" || !strings.Contains(stderr, i18n.T("cli.init.powershell.line1")) {
		t.Fatalf("output: %s %s %v", out, stderr, err)
	}
}
