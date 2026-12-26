package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

func TestDesktopAssets(t *testing.T) {
	names := []string{
		"cc-select_1.0.0_windows_x64.zip",
		"old-cc-select-desktop_1.0.0_windows_x64.zip",
		"cc-select-desktop_1.0.0_windows_x64-installer.exe",
		"cc-select-desktop_1.0.0_windows_x64.zip.sha256",
		"cc-select-desktop_1.0.0_windows_x64.zip",
		"cc-select-desktop_1.0.0_linux_x64.AppImage",
		"cc-select-desktop_1.0.0_darwin_arm64.zip",
	}
	var assets []github.ReleaseAsset
	for _, name := range names {
		assets = append(assets, github.ReleaseAsset{Name: name})
	}
	for _, tc := range []struct {
		platform, arch string
		want           int
	}{
		{"windows", "amd64", 4}, {"linux", "amd64", 5}, {"darwin", "arm64", 6}, {"darwin", "amd64", -1},
	} {
		req := updater.CheckRequest{Platform: tc.platform, Arch: tc.arch}
		if index := desktopAssetMatcher(req, assets); index != tc.want {
			t.Errorf("%+v matched index %d", tc, index)
		}
		if index := desktopAssetMatcher(req, assets[:1]); index != -1 {
			t.Errorf("matched CLI: %d", index)
		}
	}
}

func TestUpdaterLifecycle(t *testing.T) {
	h := &updaterHolder{}
	ctx := context.Background()
	if _, err := h.Check(ctx); !errors.Is(err, errUpdaterNotReady) {
		t.Fatalf("unbound check: %v", err)
	}
	if err := h.DownloadAndInstall(ctx); !errors.Is(err, errUpdaterNotReady) {
		t.Fatalf("unbound install: %v", err)
	}
	if err := h.Restart(ctx); !errors.Is(err, errUpdaterNotReady) {
		t.Fatalf("unbound restart: %v", err)
	}
	svc := &fakeUpdater{release: newRel("1.0.0")}
	svc.release.Metadata = map[string]any{"github.release.htmlURL": "https://github.com/matiastang/cc-select/releases/tag/v1.0.0"}
	h.svc = svc
	handler := newUpdateBridge("0.1.0", h, nil)
	if rec := doReq(handler, http.MethodGet, "/api/v1/update/check"); !strings.Contains(rec.Body.String(), "/releases/tag/v1.0.0") {
		t.Errorf("missing changelog link: %s", rec.Body.String())
	}
	doReq(handler, http.MethodPost, "/api/v1/update")
	if r := doReq(handler, http.MethodGet, "/api/v1/update/check"); !strings.Contains(r.Body.String(), "staged") {
		t.Fatalf("reload lost state: %s", r.Body.String())
	}
	doReq(handler, http.MethodPost, "/api/v1/update/restart")
	if svc.checks != 1 || svc.instN != 1 || svc.restarts != 1 {
		t.Fatalf("lost update: %+v", svc)
	}
	app := &application.App{Updater: updater.New(nil)}
	initUpdater(app, "v1.2.3")
	if app.Updater.CurrentVersion() != "1.2.3" || app.Updater.State() != updater.StateIdle {
		t.Fatal("updater configuration")
	}
}

func TestDesktopBindingsAndDefaults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(home, "providers.json"))
	t.Setenv("CC_SELECT_INSTALL_DIR", "")
	t.Setenv("APPDIR", "")
	t.Setenv("HOME", home)
	h := &autostartHolder{}
	if err := h.sync(prefs.DefaultDesktopPrefs()); err != nil {
		t.Fatal(err)
	}
	svc := &fakeAutostart{}
	h.svc = loginService(svc)
	if err := h.sync(prefs.DesktopPrefs{AutoStart: true}); err != nil || !slices.Equal(svc.enabled, []bool{true}) {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && !slices.Equal(defaultInstallDirs(), []string{"/usr/local/bin", filepath.Join(home, ".bin")}) {
		t.Fatalf("bad install paths %v", defaultInstallDirs())
	}
	path, _ := os.Executable()
	if notificationsSupported() != (runtime.GOOS != "darwin" || strings.Contains(path, ".app/Contents/MacOS/")) {
		t.Fatal("invalid notification support")
	}
	cfg := config.Default()
	cfg.Providers["z"] = config.Provider{ID: "z"}
	cfg.Providers["a"] = config.Provider{ID: "a"}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	providers, err := sortedProviders()
	if err != nil || len(providers) != 3 || providers[0].ID != "a" || providers[2].ID != "z" {
		t.Fatalf("providers %+v %v", providers, err)
	}
	if err := os.WriteFile(filepath.Join(home, "providers.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := sortedProviders(); err == nil {
		t.Fatal("invalid providers accepted")
	}
}

func TestEmbeddedCLIPayload(t *testing.T) {
	dest := filepath.Join(t.TempDir(), cliFileName())
	bytes, err := embeddedCliFS.ReadFile("assets/cli/" + cliFileName())
	got := extractEmbeddedCli(dest)
	if os.IsNotExist(err) {
		if got == nil || !strings.Contains(got.Error(), "make desktop-build") {
			t.Fatalf("missing CLI: %v", got)
		}
		return
	}
	out, readErr := os.ReadFile(dest)
	if got != nil || readErr != nil || !slices.Equal(out, bytes) {
		t.Fatalf("CLI extraction: %v %v", got, readErr)
	}
}

type testWindow struct {
	application.Window
	minimised bool
	calls     []string
}

func (w *testWindow) Show() application.Window { w.calls = append(w.calls, "show"); return w }
func (w *testWindow) Hide() application.Window { w.calls = append(w.calls, "hide"); return w }
func (w *testWindow) Focus()                   { w.calls = append(w.calls, "focus") }
func (w *testWindow) IsMinimised() bool        { return w.minimised }
func (w *testWindow) UnMinimise()              { w.calls = append(w.calls, "restore") }

func TestTrayLifecycle(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(root, "providers.json"))
	for _, tc := range []struct {
		name     string
		prefs    string
		resident bool
	}{
		{"defaults", "{}", true}, {"unreadable", "{", true}, {"no tray", `{"desktop":{"trayResident":false}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "prefs.json"), []byte(tc.prefs), 0600); err != nil {
				t.Fatal(err)
			}
			win := &testWindow{}
			e := &application.WindowEvent{}
			closeToTray(e, win, func() { win.calls = append(win.calls, "refresh") }, func() { win.calls = append(win.calls, "quit") })
			want := []string{"quit"}
			if tc.resident {
				showWindow(win)
				want = []string{"hide", "refresh", "show", "focus"}
			}
			if e.IsCancelled() != tc.resident || !slices.Equal(win.calls, want) {
				t.Fatalf("unexpected window state: %v", win.calls)
			}
		})
	}
	win := &testWindow{minimised: true}
	showWindow(win)
	if !slices.Equal(win.calls, []string{"restore", "show", "focus"}) {
		t.Fatalf("minimised: %v", win.calls)
	}
}

func TestCLIFailedExtractionPreservesExistingExecutable(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, cliFileName())
	if err := os.WriteFile(dest, []byte("original"), 0700); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("incomplete payload")
	err := stageCLI(dest, func(tmp string) error {
		if err := os.WriteFile(tmp, []byte("incomplete"), 0600); err != nil {
			t.Fatal(err)
		}
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatalf("lost extraction error: %v", err)
	}
	if got, _ := os.ReadFile(dest); string(got) != "original" {
		t.Fatalf("lost executable: %s", got)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("leaked stage: %v, %v", entries, err)
	}
	withLookPath(t, t.TempDir())
	targets := []string{t.TempDir()}
	h := newDesktopAPI(desktopAPIOptions{
		TargetDirs: func() []string { return targets },
		ExtractCli: func(string) error { return failed },
	})
	if r := postInstall(h, "{}"); r.Code != 500 || !strings.Contains(r.Body.String(), failed.Error()) {
		t.Fatalf("response: %d %s", r.Code, r.Body.String())
	}
}

func TestAppImageLoginRejectsMissingOrInvalidExecutable(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDIR", filepath.Join(root, ".mount"))
	file := filepath.Join(root, "autostart", "cc-select.desktop")
	for _, path := range []string{root, filepath.Join(root, "missing"), filepath.Join(root, "invalid\npath")} {
		svc := imageLogin{file: file, path: path}
		if err := svc.Enable(); err == nil {
			t.Fatalf("accepted path %s", path)
		}
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("invalid autostart file created")
	}
}

func TestAutoCheckRejectsInvalidSettings(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(root, "providers.json"))
	if err := os.WriteFile(filepath.Join(root, "prefs.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if autoCheckEnabled("1.0.0") {
		t.Fatal("corrupt prefs triggered a network check")
	}
	if r := doReq(newDesktopAPI(desktopAPIOptions{}), http.MethodGet, "/api/v1/desktop/settings"); r.Code != 500 {
		t.Fatalf("prefs: %d", r.Code)
	}
}
