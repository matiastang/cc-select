package routes

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultRoutePathRequiresHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CC_SELECT_CONFIG", "")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if got, err := Path(); err != nil || got != filepath.Join(home, ".cc-select", "routes.json") {
		t.Fatalf("route path %q: %v", got, err)
	}
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if _, err := Load(); err == nil {
		t.Error("loaded routes without a home")
	}
	if err := Save(&Table{}); err == nil {
		t.Error("saved routes without a home")
	}
	if _, err := Prune(time.Hour); err == nil {
		t.Error("pruned without a home")
	}
}

func TestCorruptRoutesCannotBeReadOrOverwritten(t *testing.T) {
	setTempRoutes(t)
	tid := NewTIDOrFatal(t)
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := Get(tid); ok {
		t.Error("unexpected route")
	}
	if _, err := List(); err == nil {
		t.Error("treated corruption as an empty table")
	}
	if err := Set(tid, "new"); err == nil {
		t.Error("accepted update to corrupt table")
	}
	if n, err := Prune(time.Hour); err == nil || n != 0 {
		t.Errorf("pruned %d: %v", n, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "{" {
		t.Fatalf("overwrote routes: %q %v", data, err)
	}
	// Failure paths must release the lock so repair and retry can complete.
	if err := Save(&Table{}); err != nil {
		t.Fatal(err)
	}
	if err := Set(tid, "new"); err != nil {
		t.Fatal(err)
	}
}

func TestRouteWriteFailurePreservesPreviousTable(t *testing.T) {
	setTempRoutes(t)
	tid := NewTIDOrFatal(t)
	if err := Set(tid, "original"); err != nil {
		t.Fatal(err)
	}
	table, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	table.Routes[0].UpdatedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := Save(table); err == nil {
		t.Fatal("accepted timestamp outside JSON range")
	}
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(path)
	lock := filepath.Join(dir, ".routes.lock")
	if err := os.Rename(lock, lock+".prior"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(lock, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Set(tid, "unexpected"); err == nil {
		t.Error("wrote without a working lock")
	}
	if route, ok := Get(tid); !ok || route.Provider != "original" {
		t.Fatalf("previous route lost: %+v", route)
	}
}

func TestRoutesRejectDirectoryAtDestination(t *testing.T) {
	setTempRoutes(t)
	dest, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dest, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Error("accepted directory")
	}
	if err := Save(&Table{}); err == nil {
		t.Error("replaced directory")
	}
	dir := filepath.Dir(dest)
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 || files[0].Name() != "routes.json" {
		t.Fatalf("temporary files remained: %v %v", files, err)
	}
	parent := filepath.Join(dir, "blocked")
	if err := os.WriteFile(parent, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC_SELECT_CONFIG", filepath.Join(parent, "providers.json"))
	if err := Save(&Table{}); err == nil {
		t.Error("accepted file as parent")
	}
}
