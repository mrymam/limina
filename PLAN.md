# 実装計画

## タスク一覧

- [ ] 1. コア型定義の実装
- [ ] 2. 設定ファイルのロード実装
- [ ] 3. Router の実装
- [ ] 4. Proxy の実装
- [ ] 5. Aggregate の実装
- [ ] 6. Gateway エントリーポイントの実装
- [ ] 7. 標準プラグインの実装

---

## 1. コア型定義の実装

**対象ファイル**
- `context.go`
- `handler.go`
- `middleware.go`
- `abort.go`

**実装内容**
- `Context` / `UpstreamContext` 構造体
- `Handler` / `UpstreamHandler` 関数型
- `Middleware` / `UpstreamMiddleware` 関数型
- `AbortError` 構造体と `Abort()` 関数

---

## 2. 設定ファイルのロード実装

**対象ファイル**
- `config/config.go`

**実装内容**
- `Config` / `RouteConfig` / `UpstreamConfig` / `AggregateConfig` / `RateLimitConfig` / `HeadersConfig` 構造体
- `Load(path string) (*Config, error)` — YAML ファイルのロード・パース

---

## 3. Router の実装

**対象ファイル**
- `router/router.go`
- `router/route.go`

**実装内容**
- `Route` 構造体（path / methods / upstream / type）
- chi を使ったルート登録・パスマッチング
- パスパラメータの抽出と `Context.Params` への格納
- ルートタイプ（proxy / aggregate）の分岐

---

## 4. Proxy の実装

**対象ファイル**
- `proxy/proxy.go`

**実装内容**
- upstream へのリクエスト転送
- ヘッダーの `pass` / `set` / `remove` 処理
- タイムアウト制御（`timeout` / `connect_timeout`）
- ロードバランシング（`round_robin` / `random` / `least_conn`）

---

## 5. Aggregate の実装

**対象ファイル**
- `aggregate/aggregate.go`

**実装内容**
- 複数 upstream への goroutine による並行リクエスト
- `context.WithTimeout` によるタイムアウト制御
- `key` ごとのレスポンスを JSON にマージ
- `partial_success` フラグによるエラー制御

---

## 6. Gateway エントリーポイントの実装

**対象ファイル**
- `limina.go`

**実装内容**
- `Gateway` 構造体
- `New()` — 設定ファイルのロードと初期化
- `Use(m Middleware)` — Handler Middleware の登録
- `UseUpstream(m UpstreamMiddleware)` — Upstream Middleware の登録
- `Run()` — HTTP サーバーの起動
- ミドルウェアチェーンの構築（逆順適用）

---

## 7. 標準プラグインの実装

**対象ファイル**
- `plugin/auth/jwt.go`
- `plugin/logger/logger.go`
- `plugin/metrics/metrics.go`
- `plugin/tracing/tracing.go`

**実装内容**

| プラグイン | 内容 |
|---|---|
| `auth/jwt` | `Authorization` ヘッダーの JWT 検証 |
| `logger` | `slog` を使ったリクエスト/レスポンスのログ出力 |
| `metrics` | Prometheus 形式のメトリクスを `/metrics` で公開 |
| `tracing` | OpenTelemetry による分散トレーシング |

