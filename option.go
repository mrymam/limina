package limina

import (
	"net/http"
	"time"
)

// HTTPClientFactory は upstream ごとに http.Client を生成する関数型。
// Transport レベルのカスタマイズ（mTLS・カスタムDNS・コネクションプール制御など）に使う。
type HTTPClientFactory func(upstream Upstream) *http.Client

// defaultHTTPClientFactory は標準の http.Client を生成するデフォルト factory。
func defaultHTTPClientFactory(_ Upstream) *http.Client {
	const timeout = 30 * time.Second
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			ResponseHeaderTimeout: timeout,
		},
	}
}

// Option は Gateway の起動オプション。
type Option func(*Gateway)

// WithHTTPClientFactory は HTTP クライアントのファクトリを差し替える。
func WithHTTPClientFactory(f HTTPClientFactory) Option {
	return func(g *Gateway) {
		g.clientFactory = f
	}
}
