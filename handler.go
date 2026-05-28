package limina

// Handler は API 1つ単位のリクエスト処理関数。
type Handler func(ctx *Context) error

// UpstreamHandler は upstream 1つ単位のリクエスト処理関数。
// aggregate の場合は upstream ごとに実行される。
type UpstreamHandler func(ctx *UpstreamContext) error
