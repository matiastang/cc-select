package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// T013（specs/003-desktop-client/tasks.md）：内置 CLI 安装器四态。
// 契约 contracts/desktop-api.md §3.3：installed / reinstalled / upgraded /
// external-binary 409（confirmOverwrite 解锁）/ permission 409（~/.bin 回落）。
// 测试策略：TempDir + 真实可执行脚本（探测/替换经真实 exec），目标目录注入。

// writeFakeCLI 在 dir 写一个可执行的假 cc-select，--version 输出 ver。
func writeFakeCLI(t *testing.T, dir, ver string) string {
	t.Helper()
	_ = os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, "cc-select")
	script := "#!/bin/sh\n" + `echo "cc-select v` + ver + `"` + "\n"
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// embedScript 返回一个"内置 CLI"写入函数：装到 dest 后 --version 输出 ver。
func embedScript(ver string) func(dest string) error {
	return func(dest string) error {
		script := "#!/bin/sh\n" + `echo "cc-select v` + ver + `"` + "\n"
		return os.WriteFile(dest, []byte(script), 0o755)
	}
}

func withLookPath(t *testing.T, dir string) {
	t.Helper()
	old := lookPathFn
	lookPathFn = func(name string) (string, error) {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
		return "", exec.ErrNotFound
	}
	t.Cleanup(func() { lookPathFn = old })
}

func TestCliInstall_CleanInstall(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix 脚本探测；windows 路径由 cliinstall_windows.go 覆盖")
	}
	target := t.TempDir()
	emptyPath := t.TempDir() // PATH 里没有 cc-select
	withLookPath(t, emptyPath)

	res, conflict, err := installEmbeddedCLI(installOptions{
		TargetDirs:       []string{target},
		EmbeddedVersion:  "0.1.0",
		ExtractEmbedded:  embedScript("0.1.0"),
		ConfirmOverwrite: false,
	})
	if err != nil || conflict != nil {
		t.Fatalf("clean install 应成功, conflict=%+v err=%v", conflict, err)
	}
	if res.Action != "installed" || res.InstalledVersion != "0.1.0" {
		t.Fatalf("res = %+v, want action=installed v0.1.0", res)
	}
	// 装完能执行且版本正确。
	out, err := exec.Command(res.InstalledPath, "--version").Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out); got != "cc-select v0.1.0\n" {
		t.Fatalf("installed --version = %q", got)
	}
}

func TestCliInstall_ReinstallSameVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix 脚本探测")
	}
	pathDir := t.TempDir()
	writeFakeCLI(t, pathDir, "0.1.0")
	withLookPath(t, pathDir)

	res, conflict, err := installEmbeddedCLI(installOptions{
		TargetDirs:      []string{pathDir},
		EmbeddedVersion: "0.1.0",
		ExtractEmbedded: embedScript("0.1.0"),
	})
	if err != nil || conflict != nil {
		t.Fatalf("same version reinstall 应幂等成功: %+v %v", conflict, err)
	}
	if res.Action != "reinstalled" {
		t.Fatalf("action = %s, want reinstalled", res.Action)
	}
}

func TestCliInstall_UpgradeOldVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix 脚本探测")
	}
	pathDir := t.TempDir()
	writeFakeCLI(t, pathDir, "0.0.7")
	withLookPath(t, pathDir)

	res, conflict, err := installEmbeddedCLI(installOptions{
		TargetDirs:      []string{pathDir},
		EmbeddedVersion: "0.1.0",
		ExtractEmbedded: embedScript("0.1.0"),
	})
	if err != nil || conflict != nil {
		t.Fatalf("升级应成功: %+v %v", conflict, err)
	}
	if res.Action != "upgraded" {
		t.Fatalf("action = %s, want upgraded", res.Action)
	}
}

func TestCliInstall_ExternalBinaryRequiresConfirm(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix 脚本探测")
	}
	pathDir := t.TempDir()
	// 外部同名二进制：--version 输出不是 cc-select 格式。
	p := filepath.Join(pathDir, "cc-select")
	_ = os.WriteFile(p, []byte("#!/bin/sh\necho 'some-other-tool 1.2'\n"), 0o755)
	withLookPath(t, pathDir)

	// 未确认 → external-binary 冲突。
	_, conflict, err := installEmbeddedCLI(installOptions{
		TargetDirs:      []string{pathDir},
		EmbeddedVersion: "0.1.0",
		ExtractEmbedded: embedScript("0.1.0"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if conflict == nil || conflict.Kind != conflictExternal {
		t.Fatalf("want external-binary conflict, got %+v", conflict)
	}

	// 确认后 → 覆盖。
	res, conflict, err := installEmbeddedCLI(installOptions{
		TargetDirs:       []string{pathDir},
		EmbeddedVersion:  "0.1.0",
		ExtractEmbedded:  embedScript("0.1.0"),
		ConfirmOverwrite: true,
	})
	if err != nil || conflict != nil {
		t.Fatalf("confirm 后应覆盖: %+v %v", conflict, err)
	}
	if res.Action != "overwritten" || res.InstalledPath != p {
		t.Fatalf("res = %+v, want overwritten at %s", res, p)
	}
}

func TestCliInstall_PermissionFallbackToWritableDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix 权限语义")
	}
	emptyPath := t.TempDir()
	withLookPath(t, emptyPath)

	// 只读目录 + 可写回落目录。
	readonly := t.TempDir()
	if err := os.Chmod(readonly, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(readonly, 0o755) })
	fallback := t.TempDir()

	res, conflict, err := installEmbeddedCLI(installOptions{
		TargetDirs:      []string{readonly, fallback},
		EmbeddedVersion: "0.1.0",
		ExtractEmbedded: embedScript("0.1.0"),
	})
	if err != nil || conflict != nil {
		t.Fatalf("应回落到可写目录: %+v %v", conflict, err)
	}
	if res.InstalledPath != filepath.Join(fallback, "cc-select") {
		t.Fatalf("installedPath = %s, want fallback", res.InstalledPath)
	}
	if res.Hint == "" {
		t.Fatalf("回落安装必须带 hint（提示把目录加入 PATH）")
	}
}

func TestCliInstall_PermissionDeniedAllDirs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix 权限语义")
	}
	emptyPath := t.TempDir()
	withLookPath(t, emptyPath)

	readonly := t.TempDir()
	_ = os.Chmod(readonly, 0o500)
	t.Cleanup(func() { _ = os.Chmod(readonly, 0o755) })

	_, conflict, err := installEmbeddedCLI(installOptions{
		TargetDirs:      []string{readonly},
		EmbeddedVersion: "0.1.0",
		ExtractEmbedded: embedScript("0.1.0"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if conflict == nil || conflict.Kind != conflictPermission {
		t.Fatalf("want permission conflict, got %+v", conflict)
	}
	if conflict.Hint == "" {
		t.Fatalf("permission 冲突必须带平台指引 hint")
	}
}

func TestParseOurVersionFormats(t *testing.T) {
	for input, want := range map[string]string{
		"cc-select 0.1.4": "0.1.4", "cc-select v0.1.4": "0.1.4", "cc-select dev": "dev",
		"cc-select v0.1.4-3-gabcd123-dirty": "0.1.4-3-gabcd123-dirty",
		"cc-select 914ef96":                 "914ef96", "cc-select version": "", "cc-select v": "", "external v1.0.0": "",
	} {
		got, ok := parseOurVersion(input)
		if got != want || ok != (want != "") {
			t.Errorf("%q: got %q, %t", input, got, ok)
		}
	}
}

func TestCliInstall_MissingNestedDirAndUnlistedExternal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix fixture avoids updating registry")
	}
	withLookPath(t, t.TempDir())
	dir := filepath.Join(t.TempDir(), "Programs", "cc-select")
	opts := installOptions{TargetDirs: []string{dir}, EmbeddedVersion: "0.1.4", ExtractEmbedded: embedScript("0.1.4")}
	if res, conflict, err := installEmbeddedCLI(opts); err != nil || conflict != nil || res.Action != "installed" {
		t.Errorf("new dir: %+v %+v %v", res, conflict, err)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, cliFileName())
	if err := os.WriteFile(path, []byte("external"), 0755); err != nil {
		t.Fatal(err)
	}
	_, conflict, err := installEmbeddedCLI(opts)
	got, _ := os.ReadFile(path)
	if err != nil || conflict == nil || conflict.Kind != conflictExternal || string(got) != "external" {
		t.Fatalf("conflict=%+v err=%v contents=%s", conflict, err, got)
	}
}

func TestDesktopInstalledOutsideCurrentPATH(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix fake CLI fixture")
	}
	dir := t.TempDir()
	t.Setenv("CC_SELECT_INSTALL_DIR", dir)
	withLookPath(t, t.TempDir())
	dest := writeFakeCLI(t, dir, "0.1.4")
	p, v, found := (pathCliDetector{}).Detect()
	if !found || p != dest || v != "0.1.4" {
		t.Errorf("path=%q version=%q found=%v", p, v, found)
	}
}

func TestDesktopRejectsUntrustedFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix fake CLI fixture")
	}
	dir := t.TempDir()
	withLookPath(t, t.TempDir())
	t.Setenv("CC_SELECT_INSTALL_DIR", dir)
	if err := os.Symlink(writeFakeCLI(t, t.TempDir(), "0.1.4"), filepath.Join(dir, "cc-select")); err != nil {
		t.Fatal(err)
	}
	if p, err := resolveDesktopCLI(); err == nil {
		t.Errorf("unexpected link: %s", p)
	}
	if _, _, found := (pathCliDetector{}).Detect(); found {
		t.Fatal("unexpected link")
	}
}

func TestAppImagePATHSkipsGUI(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix fixture")
	}
	mount := t.TempDir()
	gui := filepath.Join(mount, "usr", "bin")
	real := t.TempDir()
	t.Setenv("APPDIR", mount)
	t.Setenv("PATH", gui+string(os.PathListSeparator)+real)
	t.Setenv("CC_SELECT_INSTALL_DIR", real)
	fake := writeFakeCLI(t, gui, "0.1.0")
	p := writeFakeCLI(t, real, "1.0.0")
	if got, err := resolveDesktopCLI(); err != nil || got != p {
		t.Errorf("resolved %q instead of %q (%v)", got, p, err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveDesktopCLI(); err == nil {
		t.Error("resolved desktop binary")
	}
	result, _, err := installEmbeddedCLI(installOptions{TargetDirs: []string{real}, EmbeddedVersion: "1.0.0", ExtractEmbedded: embedScript("1.0.0")})
	if err != nil || result.InstalledPath != p {
		t.Errorf("wrote %q instead of %q (%v)", result.InstalledPath, p, err)
	}
	if _, v, _ := inspectCLI(fake); v != "0.1.0" {
		t.Error("GUI was overwritten")
	}
}

func TestCliInstall_BlocksDowngradeAndManagedTargets(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix script fixture")
	}
	for _, tc := range []struct {
		name, folder, version, embedded, want string
		link                                  bool
	}{
		{"newer", "bin", "0.11.0", "v0.2.0", "newer", false},
		{"prerelease", "bin", "0.2.0", "0.2.0-beta.1", "newer", false},
		{"brew", "Cellar/cc-select/0.1/bin", "0.1.0", "0.2.0", "managed", false},
		{"shim", "scoop/shims", "0.1.0", "0.2.0", "managed", false},
		{"link", "bin", "0.1.0", "0.2.0", "managed", true},
		{"dev", "bin", "dev", "0.2.0", "unversioned", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), tc.folder)
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "cc-select")
			if tc.link {
				if err := os.Symlink(writeFakeCLI(t, t.TempDir(), tc.version), path); err != nil {
					t.Fatal(err)
				}
			} else {
				writeFakeCLI(t, dir, tc.version)
			}
			withLookPath(t, dir)
			before, _ := os.Lstat(path)
			for _, confirmed := range []bool{false, true} {
				_, conflict, err := installEmbeddedCLI(installOptions{EmbeddedVersion: tc.embedded, ConfirmOverwrite: confirmed, ExtractEmbedded: embedScript(tc.embedded)})
				if err != nil || conflict == nil || conflict.Kind != tc.want {
					t.Errorf("conflict=%+v, want %s; err=%v", conflict, tc.want, err)
				}
			}
			after, _ := os.Lstat(path)
			if !os.SameFile(before, after) {
				t.Error("protected target overwritten")
			}
		})
	}
}
