package config

import (
	"fmt"
	"github.com/cc-select/cc-select/internal/filelock"
	"path/filepath"
	"reflect"
)

// Lock guards the complete provider transaction, including profile updates.
func Lock() (func(), error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	return filelock.Acquire(filepath.Join(filepath.Dir(path), ".providers.lock"))
}

// ReloadFor merges independent edits after user input. Caller holds Lock.
func (c *Config) ReloadFor(id string) error {
	current, err := Load()
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(c.Providers[id], current.Providers[id]) || current.HasID(id) && current.Providers[id].ID == "" {
		return fmt.Errorf("provider %q changed during editing", id)
	}
	*c = *current
	return nil
}
