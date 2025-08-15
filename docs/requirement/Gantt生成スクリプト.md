# Gantt/CLI（Go, Cobra）要件

✅ **実装済み**

## 目的
- `tasks.txt` を入力として各種生成・検証を行う Go CLI を提供する。
- サブコマンドで機能を分割し、面倒な呼び出しは Taskfile から簡単に実行できるようにする。

## 前提
- 言語: Go 1.23
- フレームワーク: Cobra（`spf13/cobra`）
- 種別集合: ルートの `kinds.txt`
- 入力ファイル: `tasks.txt`（TaskPaper風。一行一タスク）

## サブコマンド設計（Cobra）
- ✅ `gantt`:
  - 役割: `tasks.txt` → Mermaid Gantt コードブロックを生成
  - 対象: `P0:` `P1:` `P2:` のみ（`Backlog:` は対象外）
  - 期日のみタスクはマイルストーン出力。`@start`+`@span` があれば期間タスク
  - フラグ: `--in`(default `tasks.txt`), `--out`(default stdout), `--title`, `--date-format`(default `YYYY-MM-DD`)
- ✅ `validate`:
  - 役劄: 形式検証（`@kind` は `kinds.txt` に厳密一致、`@due` は `YYYY-MM-DD`、`@repeat` は `daily|weekdays|weekly|monthly`。`@due` と `@repeat` は排他）
  - 出力: 違反行の一覧（行番号/理由）。違反ありで終了コード1
- ✅ `sort`:
  - 役割: @due日付順でタスクをソート
  - フラグ: `--in`(default `tasks.txt`), `--out`(default stdout)
- ✅ `version` / `completion`:
  - 役割: バージョン表示、シェル補完生成
- ☐ 予約（将来）: `dashboard`, `agenda`

## 入力ルール（抜粋）
- セクション: `P0:`, `P1:`, `P2:`, `Backlog:`
- 必須: `@kind(<KIND>)` と `@due(YYYY-MM-DD)`

## 出力（Mermaid Gantt）
- ヘッダ: ```mermaid + `gantt`, `dateFormat YYYY-MM-DD`、任意で `title`
- セクション順: P0 → P1 → P2
- タスク表現:
  - マイルストーン: `タスク名 :milestone, 2025-08-20, 0d`
  - 期間タスク: `タスク名 :active, 2025-08-10, 5d`
- ステータス装飾: `doing→active`, `done→done`, `blocked→crit`
- ソート: 日付（`@due` or `@start`）昇順 → タスク名昇順の安定ソート

## Taskfile 統合（簡便呼び出し） ✅
`Taskfile.yml` から Cobra サブコマンドをラップする。

```yaml
version: '3'
tasks:
  gantt:
    cmds: ["./tp gantt --in tasks.txt --out - --title 'Roadmap'"]
  validate:
    cmds: ["./tp validate --in tasks.txt"]
  sort:
    cmds: ["./tp sort --in tasks.txt --out tasks.txt"]
  build:
    cmds: ["go build -o tp ./cmd/tp"]
  test:
    cmds: ["go test ./..."]
```

## エラー方針 ✅
- パース不能/日付不正/未知kindは警告ログ＋該当行スキップ。
- `validate` は違反件数>0で終了コード1。`gantt` は致命的入出力時のみ非0終了。

## 実装状況

### 完了済み機能
- ✅ `tp gantt` コマンド
- ✅ `tp validate` コマンド
- ✅ `tp sort` コマンド
- ✅ Taskfile統合
- ✅ E2Eテスト（testscript）
- ✅ ユニットテスト
- ✅ CI/CD（GitHub Actions）

### 未実装機能
- ✅ `tp version` コマンド
- ✅ `tp completion` コマンド
- ☐ `tp dashboard` コマンド
- ☐ `tp agenda` コマンド

## 実装メモ ✅
- 構成: `cmd/tp/main.go`（root cmd）とサブコマンド
- 解析: `internal/parser` パッケージでTaskPaper形式をパース
- バリデーション: `internal/validator` パッケージで形式検証
- Gantt生成: `internal/gantt` パッケージでMermaid形式生成
- ソート: `internal/sorter` パッケージで日付順ソート
- ビルド: `go build -o tp ./cmd/tp`
- テスト: testscriptを使用したE2Eテスト + ユニットテスト
