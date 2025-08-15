# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## プロジェクト概要

TaskPaper形式のタスク管理システム。`tasks.txt`を中心に優先度別タスク管理とGanttチャート生成を行う。

## 重要なファイル構成

### workスコープ（デフォルト）
- **`tasks.txt`**: メインのタスク管理ファイル（TaskPaper形式）
- **`kinds.txt`**: `@kind`タグで使用可能な値の定義（厳密一致必須）

### privateスコープ
- **`private/tasks.txt`**: プライベートタスク管理ファイル
- **`private/kinds.txt`**: プライベート用kinds定義

### ドキュメント
- **`docs/rules.md`**: タスク記述形式の詳細ルール
- **`docs/requirement/Gantt生成スクリプト.md`**: Go CLI（Cobra）の実装要件
- **`docs/requirement/private-scope.md`**: work/privateスコープ分離仕様

## タスク記述ルール

### セクション
- `P0:`, `P1:`, `P2:`, `Backlog:`, `Done:` の5つ
- P0は最大5件に制限
- Doneは完了したタスクを記録

### 必須タグ
- `@kind(<値>)`: `kinds.txt`から厳密一致で選択
- `@due(YYYY-MM-DD)`: 期限日（Doneセクションでは完了日）

### 形式例
```
P0:
- タスク名 @due(2025-08-15) @kind(task) @status(doing)
Done:
- 完了タスク @due(2025-08-10) @kind(task) @status(done)
```

## 開発コマンド

### Go CLI（tp）
```bash
# workスコープ（デフォルト）
tp validate                      # tasks.txtを検証
tp gantt --out - --title 'Work'  # Gantt生成
tp sort                          # ソート

# work/privateスコープ明示
tp work validate                 # workスコープ
tp private validate              # privateスコープ
tp private gantt --out -         # privateのGantt

# ビルド
go build -o tp ./cmd/tp
```

### 出力ファイル
- `gantt.md`: Ganttチャート（`task gantt`コマンドで生成）
- `dashboard.md`（優先度別一覧+Gantt）
- `agenda.md`（1on1用）

## バリデーション規則

1. `@kind`の値は`kinds.txt`に定義された値と厳密一致
2. `@due`は`YYYY-MM-DD`形式のみ
3. DoneセクションのタスクはGantt対象外
4. P0/P1/P2のタスクのみがGantt生成対象

## コミット規約

Conventional Commits形式:
- `feat:` 機能追加
- `fix:` バグ修正
- `docs:` ドキュメント更新
- `chore:` その他の変更

## 作業時の注意事項

- **言語**: 日本語で記述・コミュニケーション
- **タスク編集**: `tasks.txt`の編集時は既存形式を厳守
- **新規kind追加**: `kinds.txt`への追加はPRで提案必須
- **検証**: 変更後は形式違反がないか確認
- **1回1コミット**: 変更は原子的にまとめる