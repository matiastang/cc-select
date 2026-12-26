package usage

import (
	"context"
	"net/http"
	"time"

	"github.com/cc-select/cc-select/internal/probe"
)

const balancePath = "/v1/users/me/balance"

// kimiBalance 适配 Kimi 开放平台余额端点（research §2.3）：GET {base}/v1/users/me/balance，
// Authorization: Bearer <token>。仅开放平台 host（api.moonshot.cn/.com）注册；
// api.kimi.com（For Coding）无公开端点——不注册，落兜底头探测后如实显示不支持。
type kimiBalance struct{}

func (kimiBalance) ID() string { return "kimi-balance" }

func (kimiBalance) Match(baseURL string) bool {
	host := hostOf(baseURL)
	return host == "api.moonshot.cn" || host == "api.moonshot.com"
}

func (kimiBalance) Query(ctx context.Context, env map[string]string, opts *probe.Options) (*Report, error) {
	var payload struct {
		AvailableBalance float64 `json:"available_balance"`
		Balance          float64 `json:"balance"`
	}
	if err := getUsageJSON(ctx, env, opts, "balance", balanceRequest, &payload); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	used := payload.Balance - payload.AvailableBalance
	if used < 0 {
		used = 0
	}
	return &Report{
		Supported: true,
		FetchedAt: now,
		Windows: []Window{
			{Type: WindowBalance, Used: f64(used), Limit: f64(payload.Balance)},
		},
	}, nil
}

func balanceRequest(ctx context.Context, base, token string) (*http.Request, error) {
	endpoint := base + balancePath

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return req, nil
}
