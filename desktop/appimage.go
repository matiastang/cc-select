package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Wails 用 os.Executable 生成 XDG 启动项。AppImage 的内部二进制位于
// 临时挂载点，退出后即消失，需改用外层 .AppImage 文件的持久路径。
func loginService(fallback autostartService) autostartService {
	if runtime.GOOS == "linux" {
		exe, _ := os.Executable()
		root, _ := os.UserConfigDir()
		if svc := appImageLogin(exe, root); svc != nil {
			return svc
		}
	}
	return fallback
}

type imageLogin struct{ file, path string }

func appImageLogin(exe, root string) autostartService {
	image := os.Getenv("APPIMAGE")
	if !inAppImage(exe) || !filepath.IsAbs(image) || !filepath.IsAbs(root) {
		return nil
	}
	return imageLogin{file: filepath.Join(root, "autostart", "cc-select.desktop"), path: image}
}

func (a imageLogin) Enable() error {
	if strings.ContainsAny(a.path, "\n\r\t") {
		return errors.New("invalid AppImage path")
	}
	fi, err := os.Stat(a.path)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() || inAppImage(a.path) {
		return errors.New("invalid AppImage executable")
	}
	dir := filepath.Dir(a.file)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".cc-select-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	// 执行参数先按 Exec 引号规则转义，再按桌面文件格式转义反斜杠。
	path := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "$", "\\$", "`", "\\`", "%", "%%").Replace(a.path)
	path = strings.ReplaceAll(path, "\\", "\\\\")
	_, err = tmp.WriteString("[Desktop Entry]\nType=Application\nName=CC Select\nExec=\"" + path + "\"\n")
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), a.file)
}

func (a imageLogin) Disable() error {
	err := os.Remove(a.file)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
