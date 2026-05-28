package limina

import "net/http"

// Context は API レベルのリクエスト/レスポンス情報を保持する。
type Context struct {
	Request  *http.Request
	Response http.ResponseWriter
	Params   map[string]string
}

// Upstream は upstream の接続先情報を保持する。
type Upstream struct {
	Host string
	Path string
}

// UpstreamContext は upstream レベルのリクエスト/レスポンス情報を保持する。
type UpstreamContext struct {
	Parent   *Context
	Request  *http.Request
	Response *http.Response
	Upstream Upstream
}
