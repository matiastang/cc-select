package secrets

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/config"
)

func TestProtectKeepsPublishedKeyUntilRetirement(t *testing.T) {
	const field = config.AuthTokenVar
	store := NewFake()
	pending := Pending{Store: store}
	initial := map[string]string{field: "old", "ANTHROPIC_API_KEY": "second", "ANTHROPIC_BASE_URL": "https://example.invalid", "ANTHROPIC_MODEL": "demo"}
	first, err := pending.Protect("glm", initial)
	if err != nil || pending.Count() != 2 || initial[field] != "old" {
		t.Fatal("incorrect initial stage", err)
	}
	for k, v := range initial {
		if k == field || k == "ANTHROPIC_API_KEY" {
			got, err := store.Get(config.KeychainService(first[k]))
			if err != nil || got != v {
				t.Error("wrong reference", k)
			}
		} else if first[k] != v {
			t.Errorf("%s changed", k)
		}
	}
	next := Pending{Store: store}
	unchanged, err := next.Protect("glm", first)
	if err != nil || !maps.Equal(unchanged, first) || next.Count() != 0 {
		t.Fatal("not idempotent")
	}
	unchanged[field] = "new"
	second, err := next.Protect("glm", unchanged)
	if err != nil || next.Count() != 1 {
		t.Fatal("rotation", err)
	}
	if err := ValidateReferences("glm", second, second); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReferences("glm", first, second); err == nil {
		t.Error("obsolete ref accepted")
	}
	oldService := config.KeychainService(first[field])
	if got, _ := store.Get(oldService); got != "old" {
		t.Fatal("old value overwritten")
	}
	Retire(store, "glm", first, second)
	if _, err = store.Get(oldService); !errors.Is(err, ErrNotFound) {
		t.Fatal("obsolete ref retained")
	}
	if len(store.data) != 2 {
		t.Fatal("live entry lost")
	}
}

func TestProtectIdentifiesFailureAndRevertsOnlyNewEntries(t *testing.T) {
	store := NewFake()
	const field = config.AuthTokenVar
	base := ServiceFor("glm", field)
	if err := store.Set(base, "previous"); err != nil {
		t.Fatal(err)
	}
	before := map[string]string{field: "new", "ANTHROPIC_API_KEY": "private"}
	p := Pending{Store: halfFailingStore{inner: store}}
	_, err := p.Protect("glm", before)
	if !errors.Is(err, errMigrateStub) || !strings.Contains(err.Error(), "glm:ANTHROPIC_API_KEY") || strings.Contains(err.Error(), "private") {
		t.Errorf("migration error does not identify the failed provider and field safely: %v", err)
	}
	if p.Count() != 1 || !errors.Is(p.Abort(err), errMigrateStub) || len(store.data) != 1 || before[field] != "new" {
		t.Error("failed to roll back")
	}
	legacy := map[string]string{field: config.KeychainPlaceholderPrefix + base}
	if err := ValidateReferences("glm", legacy, legacy); err != nil {
		t.Error(err)
	}
	Retire(store, "glm", legacy, nil)
	if got, _ := store.Get(base); got != "previous" {
		t.Fatal("pre-existing entry removed")
	}
	for _, suffix := range []string{":x", ":" + strings.Repeat("z", 32)} {
		bad := map[string]string{field: legacy[field] + suffix}
		if err := ValidateReferences("glm", bad, bad); err == nil {
			t.Error("invalid suffix accepted")
		}
	}
}

// halfFailingStore 只对特定 service 失败。
type halfFailingStore struct{ inner SecretStore }

func (h halfFailingStore) Get(s string) (string, error) { return h.inner.Get(s) }
func (h halfFailingStore) Set(s, v string) error {
	if strings.Contains(s, "ANTHROPIC_API_KEY") {
		return errMigrateStub
	}
	return h.inner.Set(s, v)
}
func (h halfFailingStore) Delete(s string) error { return h.inner.Delete(s) }

var errMigrateStub = &migrateStubError{}

type migrateStubError struct{}

func (*migrateStubError) Error() string { return "locked" }
