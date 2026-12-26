package usage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/cc-select/cc-select/internal/probe"
)

const maxUsageBody = 128 << 10

// 适配器决定请求地址与认证形式，公共查询流程限制响应大小并处理错误脱敏。
type usageRequest func(ctx context.Context, base, token string) (*http.Request, error)

func getUsageJSON(ctx context.Context, env map[string]string, opts *probe.Options, name string, build usageRequest, payload any) error {
	token := strings.TrimSpace(env["ANTHROPIC_AUTH_TOKEN"])
	if token == "" {
		return fmt.Errorf("missing ANTHROPIC_AUTH_TOKEN")
	}
	base := strings.TrimRight(strings.TrimSpace(env["ANTHROPIC_BASE_URL"]), "/")
	req, err := build(ctx, base, token)
	if err != nil {
		return err
	}

	resp, err := probe.NewClient(opts).Do(req)
	if err != nil {
		return sanitizeErr(err, token)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxUsageBody))
	if err != nil {
		return sanitizeErr(err, token)
	}
	if resp.StatusCode != http.StatusOK {
		return sanitizeErr(fmt.Errorf("%s endpoint status %d", name, resp.StatusCode), token)
	}
	if err := json.Unmarshal(body, payload); err != nil {
		return sanitizeErr(err, token)
	}
	return nil
}
