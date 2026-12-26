package secrets

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/cc-select/cc-select/internal/config"
)

var sensitiveVars = []string{config.AuthTokenVar, "ANTHROPIC_API_KEY"}

// Pending holds only newly created entries. Readers of the previous snapshot
// must never resolve a new value against the old provider URL.
type Pending struct {
	Store   SecretStore
	created []string
}

func (p *Pending) Protect(id string, input map[string]string) (map[string]string, error) {
	env := maps.Clone(input)
	for _, field := range sensitiveVars {
		value := env[field]
		if value == "" || config.IsKeychainPlaceholder(value) {
			continue
		}
		var nonce [16]byte
		if _, err := rand.Read(nonce[:]); err != nil {
			return nil, err
		}
		service := ServiceFor(id, field) + ":" + hex.EncodeToString(nonce[:])
		if err := p.Store.Set(service, value); err != nil {
			return nil, fmt.Errorf("keychain write failed for %s:%s: %w", id, field, err)
		}
		p.created = append(p.created, service)
		env[field] = config.KeychainPlaceholderPrefix + service
	}
	return env, nil
}

// Abort never deletes a pre-existing reference, even after a partial write.
func (p *Pending) Abort(cause error) error {
	for _, service := range p.created {
		cause = errors.Join(cause, p.Store.Delete(service))
	}
	p.created = nil
	return cause
}

func ownsReference(id, field, ref string) bool {
	service := config.KeychainService(ref)
	base := ServiceFor(id, field)
	if service == base {
		return true
	}
	suffix, ok := strings.CutPrefix(service, base+":")
	if !ok || len(suffix) != 32 {
		return false
	}
	_, err := hex.DecodeString(suffix)
	return err == nil
}

// Retire is best effort after publication. A cleanup failure cannot undo a
// committed edit. Keep legacy unversioned entries shared by older configs.
func Retire(store SecretStore, id string, old, next map[string]string) {
	for _, field := range sensitiveVars {
		ref := old[field]
		service := config.KeychainService(ref)
		if ref != next[field] && ownsReference(id, field, ref) && service != ServiceFor(id, field) {
			_ = store.Delete(service)
		}
	}
}

func (p *Pending) Count() int { return len(p.created) }
