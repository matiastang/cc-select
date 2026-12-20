package router

import (
	"fmt"
	"testing"

	"github.com/cc-select/cc-select/internal/secrets"
)

func TestResolve_PlainValuePassesThrough(t *testing.T) {
	r := NewKeychainResolver(secrets.NewFake())
	for _, v := range []string{"", "https://api.example.com", "glm-5.1", "$notkeychain:x"} {
		got, err := r.Resolve(v)
		if err != nil || got != v {
			t.Errorf("非占位应原样返回 %q: got %q err=%v", v, got, err)
		}
	}
}

func TestResolve_PlaceholderFromKeychain(t *testing.T) {
	store := secrets.NewFake()
	_ = store.Set("cc-select:glm:ANTHROPIC_AUTH_TOKEN", "sk-real")
	r := NewKeychainResolver(store)

	got, err := r.Resolve("$keychain:cc-select:glm:ANTHROPIC_AUTH_TOKEN")
	if err != nil || got != "sk-real" {
		t.Errorf("占位应解析为真值: got %q err=%v", got, err)
	}
}

func TestResolve_ReflectsRotationAndRemoval(t *testing.T) {
	store := secrets.NewFake()
	const service = "cc-select:glm:ANTHROPIC_AUTH_TOKEN"
	const placeholder = "$keychain:" + service
	resolver := NewKeychainResolver(store)
	for _, value := range []string{"before", "rotated"} {
		if err := store.Set(service, value); err != nil {
			t.Fatal(err)
		}
		if got, err := resolver.Resolve(placeholder); err != nil || got != value {
			t.Errorf("stale key after rotation, err=%v", err)
		}
	}
	if err := store.Delete(service); err != nil {
		t.Fatal(err)
	}
	if got, err := resolver.Resolve(placeholder); err == nil || got != "" {
		t.Error("deleted key retained")
	}
}

// failingStore 模拟 keychain 故障。
type failingStore struct{}

func (failingStore) Get(string) (string, error) { return "", fmt.Errorf("keychain locked") }
func (failingStore) Set(string, string) error   { return nil }
func (failingStore) Delete(string) error        { return nil }

func TestResolve_StoreErrorIsDiagnostic(t *testing.T) {
	r := NewKeychainResolver(failingStore{})
	_, err := r.Resolve("$keychain:cc-select:glm:ANTHROPIC_AUTH_TOKEN")
	if err == nil {
		t.Fatal("keychain 取值失败应报错")
	}
	// 可诊断：错误应点名 service，方便用户定位是哪条密钥取不到。
	if !containsStr(err.Error(), "cc-select:glm:ANTHROPIC_AUTH_TOKEN") {
		t.Errorf("错误应含 service 名: %v", err)
	}
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && indexStr(s, sub) >= 0
}

func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
