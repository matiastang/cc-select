package app

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/cc-select/cc-select/internal/router"
	"github.com/cc-select/cc-select/internal/secrets"
)

// SaveProvider is shared by CLI and HTTP writers holding config.Lock.
// Render the profile before publishing metadata. Restore its prior contents on commit failure.
func (a *App) SaveProvider(p config.Provider, raw []byte) error {
	old := a.Config.Providers[p.ID].Env
	if err := secrets.ValidateReferences(p.ID, p.Env, old); err != nil {
		return err
	}
	pending := secrets.Pending{Store: a.Secrets}
	if a.Prefs.KeychainEnabled {
		env, err := pending.Protect(p.ID, p.Env)
		if err != nil {
			return pending.Abort(err)
		}
		p.Env = env
	}
	if err := a.publishProvider(p, raw); err != nil {
		return pending.Abort(err)
	}
	secrets.Retire(a.Secrets, p.ID, old, p.Env)
	return nil
}

func (a *App) publishProvider(p config.Provider, raw []byte) error {
	mode := prefs.ResolveMode("", p.IsolationMode, a.Prefs.IsolationMode)
	p.ProfileMode = mode
	p.Generation = rand.Text()
	dir, err := profile.RuntimeDir(p.ID, mode, "")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "settings.json")
	old, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if mode == prefs.ModeFull && len(raw) > 0 {
		_, err = profile.WriteFullSettings(p.ID, raw, p.Env)
	} else {
		_, _, err = router.SyncProfile(p.ID, p.Env, mode)
	}
	if err != nil {
		return err
	}
	previous, exists := a.Config.Providers[p.ID]
	a.Config.Providers[p.ID] = p
	if err = config.Save(a.Config); err == nil {
		return nil
	}
	if exists {
		a.Config.Providers[p.ID] = previous
	} else {
		delete(a.Config.Providers, p.ID)
	}
	if p.ID == config.OfficialProviderID {
		return err
	}
	if old != nil {
		return errors.Join(err, profile.RestoreSettings(dir, old))
	}
	return errors.Join(err, os.Remove(path))
}

// DeleteProvider never starts deleting profile data if metadata cannot be committed.
func (a *App) DeleteProvider(id string) error {
	previous, err := a.Config.Provider(id)
	if err != nil {
		return err
	}
	delete(a.Config.Providers, id)
	if err = config.Save(a.Config); err != nil {
		a.Config.Providers[id] = previous
		return err
	}
	if err = profile.Remove(id); err != nil {
		a.Config.Providers[id] = previous
		return errors.Join(err, config.Save(a.Config))
	}
	secrets.Retire(a.Secrets, id, previous.Env, nil)
	return nil
}
