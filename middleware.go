package limina

// Middleware は Handler をラップして前後に処理を差し込む。
type Middleware func(next Handler) Handler

// UpstreamMiddleware は UpstreamHandler をラップして前後に処理を差し込む。
type UpstreamMiddleware func(next UpstreamHandler) UpstreamHandler

// chain は登録された Middleware を逆順に適用してチェーンを構築する。
// 呼び出し順は登録順になる。
func chain(middlewares []Middleware, final Handler) Handler {
	h := final
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

// chainUpstream は登録された UpstreamMiddleware を逆順に適用してチェーンを構築する。
func chainUpstream(middlewares []UpstreamMiddleware, final UpstreamHandler) UpstreamHandler {
	h := final
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}
