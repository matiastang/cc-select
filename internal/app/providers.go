package app

import (
	"errors"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/cc-select/cc-select/internal/router"
	"os"
)

// SaveProvider is shared by CLI and HTTP writers holding config.Lock.
// Render the profile before publishing metadata. Restore its prior contents on commit failure.
func (a *App) SaveProvider(p config.Provider, raw []byte) error {
	old, err := profile.ReadRaw(p.ID)
	if err != nil {
		return err
	}
	mode := prefs.ResolveMode("", p.IsolationMode, a.Prefs.IsolationMode)
	if mode == prefs.ModeFull && len(raw) > 0 {
		_, err = profile.EnsureRaw(p.ID, raw)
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
		_, rollback := profile.EnsureRaw(p.ID, old)
		return errors.Join(err, rollback)
	}
	path, pathErr := profile.Path(p.ID)
	if pathErr != nil {
		return errors.Join(err, pathErr)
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
	return nil
}
