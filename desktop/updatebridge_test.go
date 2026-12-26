package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

// T020（specs/003-desktop-client/tasks.md）：更新桥契约（contracts/desktop-api.md §2）。
// check 与 Web 端点同构。桌面更新只暂存，用户确认后 POST restart。
// 并发锁 409；校验失败 422；其他 500；check 失败温和降级不 5xx。

type fakeUpdater struct {
	release    *updater.Release
	checkIn    error
	instErr    error
	started    chan struct{}
	block      chan struct{} // 非nil时 DownloadAndInstall 阻塞直到关闭
	instN      int
	checks     int
	restarts   int
	restartErr error
}

func (f *fakeUpdater) Check(context.Context) (*updater.Release, error) {
	f.checks++
	return f.release, f.checkIn
}
func (f *fakeUpdater) DownloadAndInstall(context.Context) error {
	f.instN++
	if f.started != nil {
		close(f.started)
	}
	if f.block != nil {
		<-f.block
	}
	return f.instErr
}

func (f *fakeUpdater) Restart(context.Context) error {
	f.restarts++
	return f.restartErr
}

func newRel(version string) *updater.Release {
	return &updater.Release{
		Version: version,
		Notes:   "notes-0.2.0",
		Artifact: updater.Artifact{
			Filename: "cc-select-desktop_0.2.0_darwin_arm64.zip",
		},
	}
}

func doReq(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestUpdateBridge_CheckHasUpdate(t *testing.T) {
	h := newUpdateBridge("0.1.0", &fakeUpdater{release: newRel("0.2.0")}, nil)
	rec := doReq(h, http.MethodGet, "/api/v1/update/check")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var out map[string]any
	json.NewDecoder(rec.Body).Decode(&out)
	if out["currentVersion"] != "0.1.0" || out["latestVersion"] != "0.2.0" || out["hasUpdate"] != true {
		t.Fatalf("body = %v", out)
	}
	if out["assetName"] != "cc-select-desktop_0.2.0_darwin_arm64.zip" || out["releaseNotes"] != "notes-0.2.0" {
		t.Fatalf("asset/notes mapping wrong: %v", out)
	}
}

func TestUpdateBridge_CheckUpToDate(t *testing.T) {
	h := newUpdateBridge("0.1.0", &fakeUpdater{release: nil}, nil)
	rec := doReq(h, http.MethodGet, "/api/v1/update/check")
	var out map[string]any
	json.NewDecoder(rec.Body).Decode(&out)
	if out["hasUpdate"] != false || out["latestVersion"] != "0.1.0" {
		t.Fatalf("up-to-date mapping wrong: %v", out)
	}
}

func TestUpdateBridge_CheckFailureDegrades(t *testing.T) {
	h := newUpdateBridge("0.1.0", &fakeUpdater{checkIn: context.DeadlineExceeded}, nil)
	rec := doReq(h, http.MethodGet, "/api/v1/update/check")
	if rec.Code != http.StatusOK {
		t.Fatalf("check 失败应温和降级 200, got %d", rec.Code)
	}
	var out map[string]any
	json.NewDecoder(rec.Body).Decode(&out)
	if out["hasUpdate"] != false {
		t.Fatalf("降级响应 hasUpdate 应为 false: %v", out)
	}
}

func TestUpdateBridge_InstallSuccess(t *testing.T) {
	f := &fakeUpdater{release: newRel("0.2.0")}
	h := newUpdateBridge("0.1.0", f, nil)
	doReq(h, http.MethodGet, "/api/v1/update/check")
	rec := doReq(h, http.MethodPost, "/api/v1/update")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	json.NewDecoder(rec.Body).Decode(&out)
	if out["status"] != "staged" || out["fromVersion"] != "0.1.0" || out["toVersion"] != "0.2.0" {
		t.Fatalf("body = %v", out)
	}
	if out["restartRequired"] != true {
		t.Fatalf("restartRequired 必须为 true（前端渲染重启卡片）: %v", out)
	}
	if f.instN != 1 {
		t.Fatalf("DownloadAndInstall 调用 %d 次", f.instN)
	}
}

func TestUpdateBridge_InstallLocked409(t *testing.T) {
	f := &fakeUpdater{started: make(chan struct{}), block: make(chan struct{})}
	h := newUpdateBridge("0.1.0", f, nil)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = doReq(h, http.MethodPost, "/api/v1/update")
	}()
	defer func() { close(f.block); <-done }()
	select {
	case <-f.started:
	case <-time.After(3 * time.Second):
		t.Fatal("第一个安装请求未进入 DownloadAndInstall")
	}
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodPost, "/api/v1/update", http.StatusConflict},
		{http.MethodPost, "/api/v1/update/restart", http.StatusConflict},
		{http.MethodGet, "/api/v1/update/check", http.StatusConflict},
		{http.MethodPost, "/api/v1/update/check", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/update/restart", http.StatusMethodNotAllowed},
	} {
		rec := doReq(h, tc.method, tc.path)
		if rec.Code != tc.status {
			t.Errorf("%s %s returned %d, want %d", tc.method, tc.path, rec.Code, tc.status)
		}
	}
}

func TestUpdateBridge_InstallChecksum422(t *testing.T) {
	h := newUpdateBridge("0.1.0", &fakeUpdater{instErr: errString("checksum mismatch: SHA256SUMS")}, nil)
	rec := doReq(h, http.MethodPost, "/api/v1/update")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("checksum 失败应 422, got %d", rec.Code)
	}
}

type errString string

func (e errString) Error() string { return string(e) }

func TestUpdateBridge_InstallOtherError500(t *testing.T) {
	h := newUpdateBridge("0.1.0", &fakeUpdater{instErr: errString("network down")}, nil)
	rec := doReq(h, http.MethodPost, "/api/v1/update")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("其他错误应 500, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "network down") {
		t.Fatalf("错误信息应透传: %s", rec.Body.String())
	}
}

func TestUpdateBridge_MethodGuards(t *testing.T) {
	h := newUpdateBridge("0.1.0", &fakeUpdater{}, nil)
	if rec := doReq(h, http.MethodPost, "/api/v1/update/check"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST check = %d, want 405", rec.Code)
	}
	if rec := doReq(h, http.MethodGet, "/api/v1/update"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET update = %d, want 405", rec.Code)
	}
}

func TestUpdateBridge_RestartOnlyAfterStaging(t *testing.T) {
	f := &fakeUpdater{release: newRel("1.2.3"), restartErr: errString("helper unavailable")}
	h := newUpdateBridge("0.1.0", f, nil)
	restart := func() int { return doReq(h, http.MethodPost, "/api/v1/update/restart").Code }
	if restart() != 409 || f.restarts != 0 {
		t.Fatal("accepted restart before staging")
	}
	if doReq(h, http.MethodGet, "/api/v1/update/restart").Code != 405 {
		t.Fatal("GET restart should not be allowed")
	}
	doReq(h, http.MethodGet, "/api/v1/update/check")
	f.release = newRel("2.0.0")
	if rec := doReq(h, http.MethodPost, "/api/v1/update"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "1.2.3") {
		t.Fatalf("wrong staged version: %s", rec.Body.String())
	}
	if f.checks != 1 || f.restarts != 0 {
		t.Fatal("unexpected recheck or restart")
	}
	if doReq(h, http.MethodPost, "/api/v1/update").Code != 409 {
		t.Fatal("replaced staged update")
	}
	if restart() != 500 || f.restarts != 1 {
		t.Fatal("restart error lost")
	}
	f.restartErr = nil
	if restart() != 204 || f.restarts != 2 || f.instN != 1 {
		t.Fatal("restart retry failed")
	}
	if restart() != 409 {
		t.Fatal("duplicate restart")
	}
}

func TestUpdateBridge_AutoCheckPreference(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(t.TempDir(), "providers.json"))
	f := &fakeUpdater{release: newRel("1.2.3")}
	var notifications []string
	h := newUpdateBridge("0.1.0", f, func(v string) { notifications = append(notifications, v) })
	path := "/api/v1/update/check"
	if err := prefs.Save(&prefs.Prefs{Desktop: &prefs.DesktopPrefs{AutoUpdateCheck: false}}); err != nil {
		t.Fatal(err)
	}
	doReq(h, http.MethodGet, path+"?auto=1")
	if f.checks != 0 {
		t.Fatal("auto check ignored user preference")
	}
	doReq(h, http.MethodGet, path)
	if f.checks != 1 {
		t.Fatal("manual check blocked")
	}
	if err := prefs.Save(&prefs.Prefs{}); err != nil {
		t.Fatal(err)
	}
	doReq(h, http.MethodGet, path+"?auto=1")
	f.release = newRel("1.2.4")
	doReq(h, http.MethodGet, path+"?auto=1")
	doReq(h, http.MethodGet, path+"?auto=1")
	if len(notifications) != 1 || notifications[0] != "1.2.4" {
		t.Fatalf("notifications=%v", notifications)
	}
	if f.checks != 4 {
		t.Fatal("auto check blocked despite opt in")
	}
}
