# 利用ガイド

## 目次

1. [はじめに](#はじめに)
2. [ルーティング](#ルーティング)
3. [アグリゲート](#アグリゲート)
4. [トラフィック制限](#トラフィック制限)
5. [標準プラグイン](#標準プラグイン)
   - [API 認証](#api-認証)
   - [オブザーバビリティ](#オブザーバビリティ)
6. [カスタムプラグイン](#カスタムプラグイン)

---

## はじめに

limina は設定ファイルとプラグインの組み合わせで API Gateway を構成します。
基本的なセットアップは設定ファイルを用意し、limina を起動するだけです。

```yaml
# limina.yaml
port: 8080
routes:
  - path: /api/v1
    upstream:
      host: http://backend:3000
```

---

## ルーティング

受信リクエストのパスやメソッドに応じて、転送先のアップストリームを振り分けます。

`upstream` はオブジェクトで、`host`（転送先ホスト）と `path`（アップストリーム側のパス）を指定します。
`path` を省略した場合は、受信リクエストのパスをそのまま転送します。

### パスベースのルーティング

```yaml
routes:
  - path: /api/users
    upstream:
      host: http://user-service:3000
      path: /users
  - path: /api/orders
    upstream:
      host: http://order-service:3001
      path: /orders
```

### メソッドベースのルーティング

```yaml
routes:
  - path: /api/users
    methods: [GET, POST]
    upstream:
      host: http://user-service:3000
      path: /users
```

### パスパラメータ

パスパラメータは `upstream.path` 内でも参照できます。

```yaml
routes:
  - path: /api/users/:id
    upstream:
      host: http://user-service:3000
      path: /internal/users/:id
```

### プレフィックスマッチ

```yaml
routes:
  - path: /api/v1/*
    upstream:
      host: http://backend:3000
      path: /*
```

### タイムアウト

```yaml
routes:
  - path: /api/v1
    upstream:
      host: http://backend:3000
      timeout: 30s
      connect_timeout: 5s
```

### ヘッダーの操作

```yaml
routes:
  - path: /api/v1
    upstream:
      host: http://backend:3000
      headers:
        pass:
          - Authorization
          - X-Request-Id
        set:
          X-Forwarded-By: limina
        remove:
          - X-Internal-Token
```

| フィールド | 説明 |
|---|---|
| `pass` | アップストリームへ転送するヘッダーを指定する。指定した場合、リストにないヘッダーは転送されない |
| `set` | 指定したヘッダーを追加・上書きして転送する |
| `remove` | 指定したヘッダーを除去してから転送する |

### ロードバランシング

`upstream.hosts` に複数のホストを指定することで、ロードバランシングが有効になります。

```yaml
routes:
  - path: /api/v1
    upstream:
      hosts:
        - http://backend-1:3000
        - http://backend-2:3000
        - http://backend-3:3000
      path: /v1
      timeout: 30s
      load_balance: round_robin  # round_robin | random | least_conn
```

---

## アグリゲート

複数のアップストリームへ並行してリクエストを送り、すべてのレスポンスをひとつにまとめてクライアントへ返します。マイクロサービス間のデータを単一のエンドポイントで集約したい場合に活用できます。

### 基本的な使い方

```yaml
routes:
  - path: /api/dashboard
    aggregate:
      - key: user
        upstream:
          host: http://user-service:3000
          path: /me
      - key: orders
        upstream:
          host: http://order-service:3001
          path: /recent
      - key: notifications
        upstream:
          host: http://notification-service:3002
          path: /unread
```

上記の設定では、3 つのアップストリームへ並行リクエストを送り、以下のような JSON にまとめて返します。

```json
{
  "user": { ... },
  "orders": [ ... ],
  "notifications": [ ... ]
}
```

### エラー時の挙動

デフォルトでは、いずれかのアップストリームがエラーを返した場合、全体をエラーとして扱います。
部分的な失敗を許容する場合は `partial_success` を有効にします。

```yaml
routes:
  - path: /api/dashboard
    aggregate:
      partial_success: true
      upstreams:
        - key: user
          upstream:
            host: http://user-service:3000
            path: /me
        - key: orders
          upstream:
            host: http://order-service:3001
            path: /recent
```

`partial_success: true` の場合、失敗したアップストリームの値は `null` となり、残りのレスポンスを返します。

```json
{
  "user": { ... },
  "orders": null
}
```

### タイムアウト

アグリゲート全体のタイムアウトを設定できます。タイムアウトを超えた時点で完了していないリクエストは `null` として扱われます（`partial_success: true` の場合のみ）。

```yaml
routes:
  - path: /api/dashboard
    aggregate:
      timeout: 5s
      partial_success: true
      upstreams:
        - key: user
          upstream:
            host: http://user-service:3000
            path: /me
```

---

## トラフィック制限

リクエストの流量を制御し、バックエンドの保護とサービスの安定稼働を実現します。

### レートリミット

```yaml
routes:
  - path: /api/v1
    upstream:
      host: http://backend:3000
    rate_limit:
      requests: 100      # リクエスト数
      window: 1m         # 集計ウィンドウ
      key: ip            # 制限の単位: ip | header | user
```

### バースト制御

```yaml
rate_limit:
  requests: 100
  window: 1m
  burst: 20  # 瞬間的に許容する超過リクエスト数
```

---

## 標準プラグイン

limina が標準で提供するプラグインはコードで追加します。
各プラグインの設定はコンストラクタや構造体のフィールドを通じて渡します。

### API 認証

#### JWT 認証

```go
import "github.com/mrymam/limina/plugin/auth"

gw := limina.New()
gw.Use(&auth.JWT{
    Secret: os.Getenv("JWT_SECRET"),
    Header: "Authorization",
    Scheme: "Bearer",
})
```

特定のルートにのみ認証を適用したい場合は、ルートに対してプラグインを追加します。

```go
gw.Route("/api/private", http.MethodGet).
    Use(&auth.JWT{Secret: os.Getenv("JWT_SECRET")}).
    Upstream("http://backend:3000")
```

### オブザーバビリティ

#### ログ

```go
import "github.com/mrymam/limina/plugin/logger"

gw.Use(&logger.Plugin{
    Level:  "info",
    Format: logger.JSON,
})
```

#### メトリクス

Prometheus 形式のメトリクスを `/metrics` エンドポイントで公開します。

```go
import "github.com/mrymam/limina/plugin/metrics"

gw.Use(&metrics.Plugin{
    Path: "/metrics",
})
```

#### トレーシング

OpenTelemetry に対応しています。

```go
import "github.com/mrymam/limina/plugin/tracing"

gw.Use(&tracing.Plugin{
    Endpoint:    "http://otel-collector:4318",
    ServiceName: "my-gateway",
})
```

---

## カスタムプラグイン

プラグインは Go の middleware パターンで実装します。
処理の前後を1つの関数に記述できるため、リクエストとレスポンスの加工をまとめて扱えます。

### 処理の流れ

```
[ クライアント ]
      ↓↑
  Handler Middleware     ← API 1つ単位で実行
      ↓↑
  Upstream Middleware    ← upstream 1つ単位で実行（upstream ごとに実行）
      ↓↑
  [ upstream ]
```

### Handler Middleware

API 1つ単位で実行されるミドルウェアです。認証・レートリミット・ログなど、リクエスト全体に関わる処理に使います。

```go
func MyMiddleware(next limina.Handler) limina.Handler {
    return func(ctx *limina.Context) error {
        // リクエスト受付時の処理
        ctx.Request.Header.Set("X-Request-Id", uuid.New().String())

        err := next(ctx)

        // レスポンス返却時の処理
        ctx.Response.Header.Set("X-Powered-By", "limina")
        return err
    }
}
```

### Upstream Middleware

upstream 1つ単位で実行されるミドルウェアです。upstream へ送信するリクエストや、受け取ったレスポンスの加工に使います。aggregate の場合は upstream ごとに実行されます。

```go
func MyUpstreamMiddleware(next limina.UpstreamHandler) limina.UpstreamHandler {
    return func(ctx *limina.UpstreamContext) error {
        // upstream へ送信する前の処理
        ctx.Request.Header.Set("X-Internal-Token", "secret")

        err := next(ctx)

        // upstream からレスポンスを受け取った後の処理
        body, _ := io.ReadAll(ctx.Response.Body)
        ctx.Response.Body = io.NopCloser(bytes.NewReader(transform(body)))
        return err
    }
}
```

### プラグインの登録

`Use` で Handler Middleware を、`UseUpstream` で Upstream Middleware を登録します。

```go
func main() {
    gw := limina.New()
    gw.Use(MyMiddleware)
    gw.UseUpstream(MyUpstreamMiddleware)
    gw.Run()
}
```

設定値を持たせたい場合は、ミドルウェアを返す関数として定義します。

```go
func WithCustomHeader(key string) limina.Middleware {
    return func(next limina.Handler) limina.Handler {
        return func(ctx *limina.Context) error {
            ctx.Request.Header.Set(key, "hello")
            return next(ctx)
        }
    }
}

gw.Use(WithCustomHeader("X-My-Header"))
```

### リクエストの中断

`limina.Abort` を返すとリクエストをその時点で中断し、クライアントにエラーレスポンスを返します。

```go
func AuthMiddleware(next limina.Handler) limina.Handler {
    return func(ctx *limina.Context) error {
        if ctx.Request.Header.Get("Authorization") == "" {
            return limina.Abort(401, "Authorization header is required")
        }
        return next(ctx)
    }
}
```
