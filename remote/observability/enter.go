// Package observability backend_admin → 日志可观测性独立仓的 S2S 出站客户端。
//
// 日志能力是增值服务，不在 A 主体核心仓；跨仓一律走对方机器面
// /beaver-observability/api/observability/machine/v1/*（client_credentials 换票 + Bearer）。
// 与 remote/{circle,doc,moment,open} 同构，不复用 core 的 RPC。
package observability

import (
	"sync"
	"time"
)

var client *Client

// Init 装配对端分配的 client_credentials，只在服务装配依赖时调用一次。
func Init(clientID, clientSecret string) {
	client = &Client{clientID: clientID, clientSecret: clientSecret}
}

type Client struct {
	clientID     string
	clientSecret string

	mu        sync.Mutex
	bearer    string
	expiresAt time.Time
}
