package prefs

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDefaultPathAndPrivateFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", "")
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	dest := filepath.Join(dir, ".cc-select", "prefs.json")
	if file, err := path(); err != nil || file != dest {
		t.Fatalf("path: %q %v", file, err)
	}
	if err := Save(&Prefs{Language: "unsupported"}); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dest); err != nil || runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("private file: %v %v", info, err)
	}
	pr, err := Load()
	if err != nil || pr.NormalizeLanguage() != "" {
		t.Fatalf("invalid language: %v %v", pr, err)
	}
}

func TestPrefsCannotResolveHome(t *testing.T) {
	t.Setenv("CC_SELECT_CONFIG", "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if _, err := Load(); err == nil {
		t.Error("read accepted missing home")
	}
	if err := Save(&Prefs{}); err == nil {
		t.Error("write accepted missing home")
	}
}

func TestPrefsRejectInvalidContent(t *testing.T) {
	setTempPrefs(t)
	file, err := path()
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(nil); err == nil {
		t.Error("saved null preferences")
	}
	for _, content := range []string{"{", "null", "[]"} {
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if pr, err := Load(); err == nil || pr != nil {
			t.Errorf("accepted %q as valid preferences", content)
		}
	}
}

func TestPrefsWriteErrorsLeaveNoTemporaryFiles(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(d, "providers.json"))
	dest := filepath.Join(d, "prefs.json")
	if err := os.Mkdir(dest, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Error("read directory as file")
	}
	if err := Save(&Prefs{}); err == nil {
		t.Fatal("replaced directory")
	}
	if files, err := os.ReadDir(d); err != nil || len(files) != 1 || files[0].Name() != "prefs.json" {
		t.Fatalf("leftovers: %v %v", files, err)
	}
	blocked := filepath.Join(d, "blocked")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(blocked, "providers.json"))
	if err := Save(&Prefs{}); err == nil {
		t.Error("accepted file as parent")
	}
}
