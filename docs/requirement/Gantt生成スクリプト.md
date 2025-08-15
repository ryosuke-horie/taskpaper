# Gantt生成スクリプト（Go）要件

## 目的
- `tasks.txt` を入力として、Mermaid Gantt のコードブロックを生成するCLIをGoで実装する。
- ダッシュボード生成系とは分離し、本ツールはGantt部分のみを出力する。

## 入力仕様（tasks.txt）
- 形式: TaskPaper風。一行一タスク。先頭が `- ` の行をタスクとして解釈。
- セクション: `P0:`, `P1:`, `P2:` のみをGantt対象に含める（`Backlog:`/`Routines:` は対象外）。
- 必須タグ: `@kind(<KIND>)`。期日タスクは `@due(YYYY-MM-DD)` が必要（`@repeat` は対象外）。
- 任意タグ: `@status(ready|doing|blocked|done)` など。`@start(YYYY-MM-DD)`, `@span(<Nd|Nw>)` を将来拡張として解釈可。
- `@kind` はルートの `kinds.txt` に厳密一致（未知は警告の上で無視）。

## 出力仕様（Mermaid）
- フォーマット: 
  - 先頭: ```mermaid + `gantt`、`dateFormat YYYY-MM-DD`。
  - セクションは P0/P1/P2 の順に `section` として出力。
- タスク行:
  - 期日だけのタスク: マイルストーンとして出力（例: `:milestone, 2025-08-20, 0d`）。
  - `@start` と `@span` が揃う場合は期間タスクとして出力（例: `:active, 2025-08-10, 5d`）。
- ステータスと装飾（Mermaidのマーカー）:
  - `@status(doing)` → `active`、`@status(done)` → `done`、`@status(blocked)` → `crit`、未指定は無指定。
- 並び順: セクション内で `@due`（または `@start`）昇順→タスク名昇順の安定ソート。

## CLI仕様
- コマンド例: `ganttgen -in tasks.txt -out - -title "Roadmap" -date-format YYYY-MM-DD`
- フラグ:
  - `-in` 入力ファイル（デフォルト: `tasks.txt`）
  - `-out` 出力パス（`-` でstdout、デフォルト: stdout）
  - `-title` Mermaidの `title`（省略可）
  - `-date-format` デフォルトは `YYYY-MM-DD`

## エラーハンドリング
- パース不能/日付不正/未知kindは stderr に警告出力し、その行はスキップ。
- 致命的エラー（入出力不能）は非0終了コード。

## 実装メモ（Go）
- 推奨: Go 1.22+。`bufio.Scanner` で読み取り、正規表現でタグ抽出。
- 日付: `time.Parse("2006-01-02")`。タイムゾーンはローカル準拠、時間は扱わない。
- テスト: サンプル `tasks.txt` に対するスナップショット比較（安定ソートを保証）。
