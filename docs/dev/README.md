# 開発環境

## 必要なツール

| ツール | バージョン | インストール |
|---|---|---|
| Go | 1.22 以上 | https://go.dev/dl/ |
| Task | 最新版 | https://taskfile.dev/installation/ |
| golangci-lint | 最新版 | https://golangci-lint.run/welcome/install/ |
| Lefthook | 最新版 | https://github.com/evilmartians/lefthook#install |

## セットアップ

依存パッケージの取得:

```sh
go mod tidy
```

Git フックの登録:

```sh
lefthook install
```

## 開発コマンド

```sh
# ビルド
task build

# テスト
task test

# テスト（詳細出力）
task test:verbose

# カバレッジ付きテスト
task test:cover

# カバレッジをブラウザで表示
task cover:show

# 静的解析
task lint

# go.mod / go.sum の整理
task tidy
```
