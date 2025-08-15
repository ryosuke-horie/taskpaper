# Task Format Rules

## 基本
- ファイル: `tasks.txt`（拡張子自由。プレーンテキスト）
- 表現: **TaskPaper風**（一行一タスク）
- セクション: `P0:`, `P1:`, `P2:`, `Backlog:`, `Routines:` の5つ（`Routines:` は定期タスク用）

## タスク行の書式（必須タグあり）
- タスク名 [@due(YYYY-MM-DD) | @repeat(<PATTERN>)] @kind(<KIND>) [任意タグ...]


### 必須タグ
- `@kind(K)` … 固定集合から選択（下記）
- 期限タスクは `@due(YYYY-MM-DD)`、定期タスクは `@repeat(<PATTERN>)` を付与（`@due` と併用しない）。

### @kind の固定集合
選択肢はプロジェクトルートの `kinds.txt` を参照してください。追加・変更はPRで提案してください。

### @repeat のパターン
- `daily` / `weekdays` / `weekly` / `monthly`（必要に応じて拡張）
- `Routines:` セクションでの利用を推奨。`@repeat` タスクは Gantt 対象外（`@due` のみ対象）。

### 任意タグ（推奨）
- `@status(ready|doing|blocked|done)`  
- `@src(gh:org/repo#123|url)` … 参照チケット  
- `@owner(name)` … 担当（チーム利用時）

## 例
P0:
- APIレスポンス改善 @due(2025-08-18) @kind(minor) @src(gh:main#123)
- 社内承認 @due(2025-08-20) @kind(mgmt) @status(blocked)

P1:
- AI活用A検証 @due(2025-08-25) @kind(ai)

P2:
- バッチ再実装 @due(2025-09-05) @kind(major)

Backlog:
- 新機能Xの調査 @due(2025-12-31) @kind(research)

Routines:
- 日次: タスク整理 @repeat(daily) @kind(ops)
- 日次: メール確認 @repeat(weekdays) @kind(ops)


## バリデーション規則
- 先頭が `- ` の行はタスクとして解釈する  
- 次のいずれかを満たさなければ **エラー**  
  - `@due(` と `@kind(` が両方存在
  - `@repeat(` と `@kind(` が両方存在
- `@due` は `YYYY-MM-DD` 形式のみ許可  
- `@repeat` は上記パターンの厳密一致  
- `@kind` は固定集合からの厳密一致（集合は `kinds.txt`）  
- セクション外のタスク行は **警告**（修正推奨）
