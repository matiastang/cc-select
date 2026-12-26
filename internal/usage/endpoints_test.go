package usage

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cc-select/cc-select/internal/probe"
)

func TestEndpointRequestContracts(t *testing.T) {
	for _, tc := range []struct {
		adapter                                 Adapter
		path, auth, language, contentType, body string
	}{
		{glmQuota{}, "/api/monitor/usage/quota/limit", "sample", "en-US,en", "application/json",
			`{"data":{"limits":[{"type":" tokens_limit ","percentage":9}]}}`},
		{kimiBalance{}, "/prefix/v1/users/me/balance", "Bearer sample", "", "",
			`{"balance":1,"available_balance":2}`},
	} {
		t.Run(tc.adapter.ID(), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != tc.path || r.Header.Get("Authorization") != tc.auth ||
					r.Header.Get("Accept-Language") != tc.language || r.Header.Get("Content-Type") != tc.contentType {
					t.Errorf("unexpected request: %s %s %v", r.Method, r.URL.Path, r.Header)
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			env := envFor(" "+srv.URL+"/prefix/// ", " sample ")
			rep, err := tc.adapter.Query(t.Context(), env, &probe.Options{Client: srv.Client()})
			if err != nil || !rep.Supported || len(rep.Windows) != 1 || rep.FetchedAt.IsZero() {
				t.Fatalf("report: %+v %v", rep, err)
			}
			window := rep.Windows[0]
			if tc.adapter.ID() == "glm" {
				if window.Percent == nil || *window.Percent != 9 {
					t.Errorf("unexpected quota %+v", window)
				}
			} else if window.Used == nil || *window.Used != 0 {
				t.Errorf("expected usage clamped to zero: %+v", window)
			}
		})
	}
}

func TestEndpointErrors(t *testing.T) {
	const secret = "sample-token"
	for name, adapter := range map[string]Adapter{"quota": glmQuota{}, "balance": kimiBalance{}} {
		t.Run(name, func(t *testing.T) {
			checkError := func(ctx context.Context, base, token, want string) {
				t.Helper()
				rep, err := adapter.Query(ctx, envFor(base, token), nil)
				if rep != nil || err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), secret) {
					t.Errorf("expected sanitized error containing %q, got %+v %v", want, rep, err)
				}
			}
			checkError(t.Context(), ":", " ", "missing ANTHROPIC_AUTH_TOKEN")
			checkError(t.Context(), ":", secret, "")
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			checkError(ctx, "http://127.0.0.1:0", secret, "canceled")
			for _, tc := range []struct {
				status             int
				body, length, want string
			}{
				{http.StatusForbidden, secret, "", name + " endpoint status 403"},
				{http.StatusOK, "{", "", "unexpected end"},
				{http.StatusOK, "{}", "100", "unexpected EOF"},
				{http.StatusOK, strings.Repeat(" ", maxUsageBody) + "{}", "", "unexpected end"},
			} {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if tc.length != "" {
						w.Header().Set("Content-Length", tc.length)
					}
					w.WriteHeader(tc.status)
					_, _ = io.WriteString(w, tc.body)
				}))
				checkError(t.Context(), srv.URL, secret, tc.want)
				srv.Close()
			}
		})
	}
}
