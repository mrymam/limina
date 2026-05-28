# 内部設計

## パッケージ構成

```
limina/
├── limina.go           # Gateway のエントリーポイント
├── context.go          # Context / UpstreamContext
├── handler.go          # Handler / UpstreamHandler 型定義
├── middleware.go        # Middleware / UpstreamMiddleware 型定義
├── abort.go            # Abort エラー
├── router/
│   ├── router.go       # ルートの登録・マッチング
│   └── route.go        # Route 構造体
├── proxy/
│   └── proxy.go        # upstream へのリクエスト転送
├── aggregate/
│   └── aggregate.go    # 複数 upstream への並行リクエストと集約
├── config/
│   └── config.go       # 設定ファイルのロード・パース
└── plugin/
    ├── auth/
    │   └── jwt.go
    ├── logger/
    │   └── logger.go
    ├── metrics/
    │   └── metrics.go
    └── tracing/
        └── tracing.go
```

---

## コアインターフェース・型定義

### Handler / Middleware

```go
// Handler は API 1つ単位のリクエスト処理関数
type Handler func(ctx *Context) error

// Middleware は Handler をラップして前後に処理を差し込む
type Middleware func(next Handler) Handler
```

### UpstreamHandler / UpstreamMiddleware

```go
// UpstreamHandler は upstream 1つ単位のリクエスト処理関数
type UpstreamHandler func(ctx *UpstreamContext) error

// UpstreamMiddleware は UpstreamHandler をラップして前後に処理を差し込む
type UpstreamMiddleware func(next UpstreamHandler) UpstreamHandler
```

### Context

```go
// Context は API レベルのリクエスト/レスポンス情報を保持する
type Context struct {
    Request  *http.Request
    Response *ResponseWriter
    Route    *router.Route
    Params   map[string]string  // パスパラメータ
}

// UpstreamContext は upstream レベルのリクエスト/レスポンス情報を保持する
type UpstreamContext struct {
    Parent   *Context           // 元のリクエストコンテキスト
    Request  *http.Request      // upstream へ送信するリクエスト
    Response *http.Response     // upstream から受け取ったレスポンス
    Upstream *config.Upstream   // 送信先 upstream の設定
}
```

### Gateway

```go
type Gateway struct {
    router              *router.Router
    handlerMiddlewares  []Middleware
    upstreamMiddlewares []UpstreamMiddleware
    config              *config.Config
}

func New() *Gateway
func (g *Gateway) Use(m Middleware)
func (g *Gateway) UseUpstream(m UpstreamMiddleware)
func (g *Gateway) Run() error
```

---

## 処理パイプライン

リクエストは以下の順序で処理されます。

```
HTTP Request
    ↓
[1] Router.Match()
    ルートを特定し、パスパラメータを抽出する
    マッチしない場合は 404 を返す
    ↓
[2] Handler Middleware Chain
    登録された Middleware を順に適用した Handler を生成し実行する
    ↓
[3] ルートタイプで分岐
    ├─ proxy    → [4a] Upstream Middleware Chain → proxy.Do()
    └─ aggregate → [4b] 各 upstream に並行して Upstream Middleware Chain → aggregate.Collect()
    ↓
[5] HTTP Response
```

---

## ミドルウェアチェーンの仕組み

登録された Middleware を逆順に適用することで、チェーンを構成します。
`net/http` の標準的なパターンと同じ実装です。

```go
func chain(middlewares []Middleware, final Handler) Handler {
    h := final
    for i := len(middlewares) - 1; i >= 0; i-- {
        h = middlewares[i](h)
    }
    return h
}
```

呼び出し順は登録順になります。

```
Use(A) → Use(B) → Use(C) と登録した場合:

A の前処理 → B の前処理 → C の前処理 → Handler → C の後処理 → B の後処理 → A の後処理
```

Upstream Middleware も同じ仕組みで構成されます。

---

## ルーティングの仕組み

### ルートの登録

設定ファイルをロードした際に `Router` へルートを登録します。
各ルートは `path`・`methods`・`upstream` 設定を持ちます。

```go
type Route struct {
    Pattern   string
    Methods   []string
    Upstream  *config.Upstream
    Type      RouteType  // proxy | aggregate
}
```

### マッチング

受信リクエストのパスとメソッドを登録済みルートと照合します。
パスパラメータ（`:id` など）はマッチング時に抽出し `Context.Params` に格納します。

登録順に評価し、最初にマッチしたルートを採用します。

---

## アグリゲートの仕組み

aggregate ルートでは、設定された複数の upstream へ並行してリクエストを送信し、すべてのレスポンスをひとつの JSON に集約して返します。

```
aggregate.Collect()
    ↓
各 upstream に対して goroutine を起動
    └─ Upstream Middleware Chain → proxy.Do() を並行実行
    ↓
全 goroutine の完了を待機（timeout あり）
    ↓
key ごとにレスポンスをマージして JSON を生成
```

`partial_success: true` の場合、エラーになった upstream の値は `null` としてマージを続行します。
`false`（デフォルト）の場合、1つでもエラーがあれば即座にエラーレスポンスを返します。

---

## 設定ファイルのロード

起動時に `limina.yaml` を読み込み、`config.Config` 構造体にパースします。
ロード後、`Router` へのルート登録と各種初期化を行います。

```go
type Config struct {
    Port   int           `yaml:"port"`
    Routes []RouteConfig `yaml:"routes"`
}

type RouteConfig struct {
    Path      string          `yaml:"path"`
    Methods   []string        `yaml:"methods"`
    Upstream  *UpstreamConfig `yaml:"upstream"`
    Aggregate []AggregateConfig `yaml:"aggregate"`
    RateLimit *RateLimitConfig  `yaml:"rate_limit"`
}

type UpstreamConfig struct {
    Host          string            `yaml:"host"`
    Hosts         []string          `yaml:"hosts"`
    Path          string            `yaml:"path"`
    Timeout       time.Duration     `yaml:"timeout"`
    ConnectTimeout time.Duration    `yaml:"connect_timeout"`
    Headers       *HeadersConfig    `yaml:"headers"`
    LoadBalance   string            `yaml:"load_balance"`
}
```

---

## エラーハンドリング

### Abort

Middleware 内で `limina.Abort` を返すと、チェーンの残りをスキップしてクライアントへエラーレスポンスを返します。

```go
type AbortError struct {
    StatusCode int
    Message    string
}

func Abort(statusCode int, message string) error {
    return &AbortError{StatusCode: statusCode, Message: message}
}
```

Gateway はレスポンス書き込み前に `AbortError` かどうかを判定し、通常のエラーと区別して処理します。
