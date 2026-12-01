package observability

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/beaver-im/beaver-server-backend/utils/ajax"
)

const (
	tokenTTL  = 30 * time.Minute
	tokenSkew = 30 * time.Second
)

// Post 本包唯一出站通道：换票 + 带票 POST /beaver-observability/api/...，信封由 ajax 拆。
func Post[Res, Req any](ctx context.Context, endpoint string, header http.Header, body Req) (*Res, error) {
	if client == nil {
		return nil, fmt.Errorf("%s：observability 端点未初始化（remote/observability.Init 未调用）", endpoint)
	}
	h, err := client.authHeader(ctx, header)
	if err != nil {
		return nil, fmt.Errorf("%s：换取出站令牌失败: %w", endpoint, err)
	}
	return ajax.Post[Res](ctx, endpoint, "", h, body)
}

func (c *Client) authHeader(ctx context.Context, header http.Header) (http.Header, error) {
	bearer, err := c.bearerToken(ctx)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	for k, vs := range header {
		for _, v := range vs {
			h.Set(k, v)
		}
	}
	h.Set("Authorization", bearer)
	return h, nil
}

func (c *Client) bearerToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.bearer != "" && time.Now().Before(c.expiresAt.Add(-tokenSkew)) {
		return c.bearer, nil
	}
	tok, expiresIn, err := GetToken(ctx, c.clientID, c.clientSecret)
	if err != nil {
		return "", err
	}
	ttl := tokenTTL
	if expiresIn > 0 {
		ttl = time.Duration(expiresIn) * time.Second
	}
	c.bearer, c.expiresAt = "Bearer "+tok, time.Now().Add(ttl)
	return c.bearer, nil
}
