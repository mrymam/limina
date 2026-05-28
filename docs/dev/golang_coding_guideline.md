# Golang コーディングガイドライン

## はじめに

この文書は Go言語による開発におけるガイドラインです。AI エージェントと開発者が共通の基準で実装・レビューできるようにすることを目的とします。

以下のガイドラインを参考に作成しています。

- https://go.dev/doc/effective_go
- https://google.github.io/styleguide/go/decisions
- https://google.github.io/styleguide/go/best-practices
- https://github.com/uber-go/guide/blob/master/style.md

---

# プロジェクト固有のガイドライン

## 言語使用方針

| 項目 | 言語 | 理由 |
|------|------|------|
| エラーメッセージ | 英語 | 国際協業、ログ検索、ツール連携 |
| ログメッセージ | 日本語 | 運用効率、障害対応の迅速性 |
| コードコメント | 日本語 | チーム内理解、ビジネスロジック説明 |

## コメント

コメントは日本語で記述してください。

## ログ

ログのメッセージは日本語で記述してください。

### log パッケージ

標準ライブラリの `log/slog` を使用します。

```go
import "log/slog"

slog.Info("リクエストを受信", slog.String("path", r.URL.Path))
slog.Error("処理に失敗", slog.String("error", err.Error()))
```

### ログレベルの使い分け

| レベル | 用途 | 例 |
|--------|------|-----|
| `Info` | 通常の動作情報 | サーバー起動、リクエスト処理 |
| `Warn` | 警告（処理は継続） | 非推奨APIの使用、リトライ |
| `Error` | エラー（処理失敗） | upstream 接続エラー |

### 構造化ログ

<table>
<thead><tr><th>Bad ❌</th><th>Good ✅</th></tr></thead>
<tbody>
<tr><td>

```go
slog.Info(fmt.Sprintf("ルート %s にマッチしました", path))
```

</td><td>

```go
slog.Info("ルートにマッチしました", slog.String("path", path))
```

</td></tr>
</tbody></table>

### 機密情報の扱い

パスワード、トークン、個人情報はログに出力しない。

---

# Go言語の一般的なガイドライン

## 命名規則

### 基本原則

- **明確さ > 簡潔さ**: 適切な変数名は短い行よりも可読性を向上させます
- 名前の長さはスコープの大きさに比例し、使用頻度に反比例させます
- 型情報の冗長性を避ける: `userSlice` より `users`、`numUsers` より `count` を使用

| 状況 | Good ✅ | Bad ❌ |
|------|---------|--------|
| ローカル変数 (短いスコープ) | `i`, `n`, `u` | `userIndex`, `numberOfItems` |
| パッケージレベル変数 | `DefaultTimeout`, `MaxRetries` | `dt`, `mr` |
| 型情報の重複 | `users []User` | `userSlice []User` |
| カウント変数 | `count` | `numUsers`, `userCount` |

### アンダースコア

Go の識別子でアンダースコアは避けます。例外は以下の3つです:

1. 生成されたコードのパッケージ
2. `*_test.go` ファイル内のテスト関数名
3. 低レベルの OS/cgo ライブラリ

### パッケージ名

- 複数単語のパッケージ名は全て小文字で区切りなし: `tabwriter` (❌ `tab_writer`)
- 汎用的な名前を避ける: `util`、`common`、`helper` は使用しない
- パッケージが提供する機能を説明する名前を使用

### 関数・メソッド名

- 呼び出し時の冗長性を避けるため、パッケージ名、レシーバ型、パラメータ名、戻り値の型を関数名に含めない
- 値を返す関数は名詞的な名前、アクションを実行する関数は動詞的な名前を使用

### レシーバ名

- メソッドレシーバは短く (1〜2文字) し、略語を使用
- 同じ型のすべてのメソッドで統一する
- `self`, `this`, `me` は使用しない

### 定数

- 定数名は MixedCaps を使用
- 値ではなく役割を反映させる

```go
// Good ✅
const (
    DefaultTimeout = 30 * time.Second
    MaxRetries     = 3
)

// Bad ❌
const (
    DEFAULT_TIMEOUT = 30 * time.Second
    kMaxRetries     = 3
)
```

### 頭字語・略語

- 名前内の頭字語や略語は同じケースにする

| 含む頭字語 | Good ✅ | Bad ❌ |
|------------|---------|--------|
| HTTP | `HTTPClient` | `HttpClient` |
| URL | `baseURL` | `baseUrl` |
| ID | `userID` | `userId` |

### 変数宣言

- ゼロ値以外の初期化には `:=` を優先
- 「空だが使用可能」を明示的に伝える場合はゼロ値宣言を使用: `var x Type`

---

## コード構成

### ファイル内のコード記述順序

1. パッケージ宣言
2. インポート
3. 定数 (const)
4. 変数 (var)
5. 型定義 (struct)
6. インターフェース (interface)
7. 初期化関数 (`New()`, `NewXxx()` など)
8. その他の関数・メソッド

### インポートのグループ化

インポートを以下のグループに整理し、各グループ間に空行を入れます:

1. 標準ライブラリ
2. サードパーティパッケージ
3. 副作用のためのインポート (`_ "package"`)

```go
import (
    "context"
    "fmt"
    "time"

    "github.com/go-chi/chi/v5"
    "gopkg.in/yaml.v3"

    _ "github.com/lib/pq"
)
```

### 条件文のフォーマット

- 複雑な条件は意図を明確にする変数名で表現
- 早期リターンを使用してネストを減らす

```go
// Good ✅
func ValidateRoute(r *Route) error {
    if r == nil {
        return errors.New("route is nil")
    }
    if r.Path == "" {
        return errors.New("path is required")
    }
    return nil
}

// Bad ❌
func ValidateRoute(r *Route) error {
    if r != nil {
        if r.Path != "" {
            return nil
        } else {
            return errors.New("path is required")
        }
    } else {
        return errors.New("route is nil")
    }
}
```

### オプションパターン

多くのパラメータを持つ関数の場合、以下の2つのパターンから選択します。

#### 1. オプション構造体パターン

すべての呼び出し元がオプションを指定する必要がある場合に使用。

```go
type GatewayOptions struct {
    Port           int
    ReadTimeout    time.Duration
    WriteTimeout   time.Duration
}

func New(opts GatewayOptions) *Gateway { ... }
```

#### 2. Functional Options パターン

ほとんどの呼び出し元がオプションを必要としない場合に使用。

```go
type Option func(*Gateway)

func WithPort(port int) Option {
    return func(g *Gateway) { g.port = port }
}

func New(opts ...Option) *Gateway {
    g := &Gateway{port: 8080}
    for _, opt := range opts {
        opt(g)
    }
    return g
}
```

---

## エラー処理

### エラーの返却

- `error` 型を最後の戻り値パラメータとして使用
- エクスポートされた関数は具象型ではなく `error` 型を返す

### エラー文字列

- **エラーメッセージは英語で記述する**
- エラーメッセージは小文字で記述し、末尾の句読点を含めない

```go
// Good ✅
errors.New("failed to read config")
fmt.Errorf("failed to connect upstream: %w", err)

// Bad ❌
errors.New("設定ファイルの読み込みに失敗しました。")
```

### エラーフロー

早期リターンを使用してネストを減らす。

```go
// Good ✅
func Process(data []byte) error {
    if len(data) == 0 {
        return errors.New("empty data")
    }

    result, err := parse(data)
    if err != nil {
        return fmt.Errorf("failed to parse: %w", err)
    }

    return save(result)
}
```

### エラーラッピング

- `fmt.Errorf` と `%w` でエラーチェーンを保持する
- `errors.Is` / `errors.As` で検査可能なチェーンを構築する

```go
if err != nil {
    return fmt.Errorf("failed to fetch upstream %s: %w", upstream.Host, err)
}
```

---

## テストのベストプラクティス

### アサーション

[testify](https://github.com/stretchr/testify) の `assert`/`require` パッケージを使用します。

- **`assert`**: テスト対象の検証。失敗してもテストの実行を継続する
- **`require`**: セットアップや前提条件の検証。失敗したらテストを即座に中断する

```go
func TestRouter_Match(t *testing.T) {
    r, err := NewRouter(config)
    require.NoError(t, err)

    route, params := r.Match("GET", "/api/users/123")
    assert.NotNil(t, route)
    assert.Equal(t, "123", params["id"])
}
```

### テーブル駆動テスト

```go
func TestRouter_Match(t *testing.T) {
    tests := []struct {
        name       string
        method     string
        path       string
        wantMatch  bool
    }{
        {name: "exact match", method: "GET", path: "/api/users", wantMatch: true},
        {name: "no match", method: "GET", path: "/unknown", wantMatch: false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            route, _ := r.Match(tt.method, tt.path)
            assert.Equal(t, tt.wantMatch, route != nil)
        })
    }
}
```

### テストヘルパー

- ヘルパー関数には `t.Helper()` を呼び出す
- セットアップの失敗には `t.Fatal` を使用する

```go
func newTestGateway(t *testing.T, configPath string) *Gateway {
    t.Helper()
    gw, err := New(configPath)
    if err != nil {
        t.Fatalf("failed to create gateway: %v", err)
    }
    return gw
}
```

---

## 言語固有のパターン

### nil スライス

```go
// Good ✅ - nil 初期化
var results []Route

// JSON で [] を返したい場合のみ
results := []Route{}
```

### パニックを起こさない

- 通常のエラー処理には `error` 戻り値を使用
- ライブラリコードでは panic を避ける

```go
// Good ✅
func ParseConfig(data []byte) (*Config, error) {
    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("failed to parse config: %w", err)
    }
    return &cfg, nil
}
```

### コンテキストの使用

- `context.Context` は常に最初のパラメータ
- 構造体に埋め込まない

```go
// Good ✅
func (p *proxy) Do(ctx context.Context, req *http.Request) (*http.Response, error) { ... }

// Bad ❌
func (p *proxy) Do(req *http.Request, ctx context.Context) (*http.Response, error) { ... }
```

---

## 並行性

### Defer でクリーンアップ

```go
func (p *proxy) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
    p.mu.Lock()
    defer p.mu.Unlock()
    // ...
}
```

### Goroutine の完了を待つ

Fire-and-Forget は使用しない。`sync.WaitGroup` や `errgroup` で完了を待つ。

```go
// Good ✅ - aggregate での並行リクエスト例
g, ctx := errgroup.WithContext(ctx)
for _, upstream := range upstreams {
    upstream := upstream
    g.Go(func() error {
        return fetch(ctx, upstream)
    })
}
if err := g.Wait(); err != nil {
    return fmt.Errorf("aggregate failed: %w", err)
}
```
