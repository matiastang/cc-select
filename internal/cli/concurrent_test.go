package cli

import (
	"github.com/cc-select/cc-select/internal/app"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"testing"
)

func TestStaleInteractiveSnapshots(t *testing.T) {
	setTempCfg(t)
	a, _ := app.New()
	b, _ := app.New()
	stale, _ := app.New()
	flags := addFlags{preset: "custom", baseURL: "https://demo.invalid", model: "test", apiKey: "fake"}
	if err := upsertProvider(a, "first", flags, prefs.ModeFull); err != nil {
		t.Fatal(err)
	}
	if err := upsertProvider(b, "second", flags, prefs.ModeFull); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil || len(cfg.Providers) != 3 {
		t.Errorf("lost provider: %+v %v", cfg, err)
	}
	if err := upsertProvider(stale, "first", flags, prefs.ModeFull); err == nil {
		t.Error("stale same-ID save should fail")
	}
}
