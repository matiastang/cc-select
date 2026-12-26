package filelock

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestAcquireSerializesIndependentHandles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", ".providers.lock")
	release, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		release()
		t.Fatalf("unexpected lock permissions: %v %v", info, err)
	}
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		close(started)
		unlock, err := Acquire(path)
		if err == nil {
			unlock()
		}
		done <- err
	}()
	<-started
	select {
	case err := <-done:
		release()
		t.Fatalf("second handle finished before release: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("second handle did not acquire released lock")
	}
}

func TestAcquireRejectsDirectoryAndInvalidParent(t *testing.T) {
	d := t.TempDir()
	parent := filepath.Join(d, "file")
	if err := os.WriteFile(parent, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{d, filepath.Join(parent, "lock")} {
		if release, err := Acquire(path); err == nil {
			release()
			t.Errorf("accepted invalid path %q", path)
		}
	}
}
