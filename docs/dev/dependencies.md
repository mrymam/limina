# 依存ライブラリ

| ライブラリ | 用途 | 選定理由 |
|---|---|---|
| `github.com/go-chi/chi/v5` | HTTP ルーティング | `net/http` 互換・軽量・パスパラメータ/ワイルドカード対応 |
| `gopkg.in/yaml.v3` | 設定ファイルのパース | Go の YAML パースにおける標準的な選択肢 |
| `github.com/golang-jwt/jwt/v5` | JWT 認証プラグイン | メンテが活発な公式後継ライブラリ |
| `github.com/prometheus/client_golang` | メトリクスプラグイン | Prometheus エコシステムの公式クライアント |
| `go.opentelemetry.io/otel` | トレーシングプラグイン | OpenTelemetry の公式 Go 実装 |
| `github.com/stretchr/testify` | テスト | アサーション・モックの標準的なライブラリ |
| `log/slog` | ロギング | Go 1.21 標準ライブラリ・外部依存なし |

## 開発ツール

| ツール | 用途 | 選定理由 |
|---|---|---|
| [Task](https://taskfile.dev/) | タスクランナー | シンプルな YAML 定義でビルド・テスト等のタスクを管理 |
| [golangci-lint](https://golangci-lint.run/) | 静的解析 | 複数の linter を一括実行できる Go の標準的な lint ツール |
| [Lefthook](https://github.com/evilmartians/lefthook) | Git フックマネージャー | pre-commit / pre-push で lint・テストを自動実行 |
