# Task Format Rules

## 基本
- ファイル: `tasks.txt`（拡張子自由。プレーンテキスト）
- 表現: **TaskPaper風**（一行一タスク）
- セクション: `P0:`, `P1:`, `P2:`, `Backlog:` の4つ

## タスク行の書式（必須タグあり）
- タスク名 @due(YYYY-MM-DD) @kind(<KIND>) [任意タグ...]


### 必須タグ
- `@due(YYYY-MM-DD)` … 期限（Backlog でも暫定で入れる。未定は入れない→Backlogへ）
- `@kind(K)` … 固定集合から選択（下記）

### @kind の固定集合
- `major`   … メジャー開発（数日〜週）  
- `minor`   … マイナー開発（〜1日）  
- `ai`      … AI活用・検証  
- `ops`     … 運用・調整・レビュー  
- `mgmt`    … マネジメント・会議  
- `research`… 調査・試行  
- `misc`    … その他（当面ここ。増やすときはPRで議論）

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


## バリデーション規則
- 先頭が `- ` の行はタスクとして解釈する  
- `@due(` と `@kind(` の両方が存在しなければ **エラー**  
- `@due` は `YYYY-MM-DD` 形式のみ許可  
- `@kind` は固定集合からの厳密一致  
- セクション外のタスク行は **警告**（修正推奨）
