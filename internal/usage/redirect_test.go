package usage

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/cc-select/cc-select/internal/probe"
)

func TestUsageAdaptersDoNotFollowRedirects(t *testing.T) {
	var calls atomic.Int32
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer receiver.Close()
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, receiver.URL, 307) }))
	defer target.Close()
	env := map[string]string{"ANTHROPIC_BASE_URL": target.URL, "ANTHROPIC_AUTH_TOKEN": "fake"}
	for _, adapter := range registry {
		t.Run(adapter.ID(), func(t *testing.T) {
			for _, opts := range []*probe.Options{nil, {Client: target.Client()}} {
				_, err := adapter.Query(t.Context(), env, opts)
				if err == nil || calls.Swap(0) != 0 {
					t.Error("redirect should fail without contacting the next URL")
				}
			}
		})
	}
}
