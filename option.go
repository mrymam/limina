package limina

import "net/http"

// HTTPClientFactory は upstream ごとに http.Client を生成する関数型。
// Transport レベルのカスタマイズ（mTLS・カスタムDNS・コネクションプール制御など）に使う。
type HTTPClientFactory func(upstream Upstream) *http.Client

// Option は Gateway の起動オプション。
type Option func(*Gateway)

// WithHTTPClientFactory は HTTP クライアントのファクトリを差し替える。
func WithHTTPClientFactory(f HTTPClientFactory) Option {
	return func(g *Gateway) {
		g.clientFactory = f
	}
}
