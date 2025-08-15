# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## プロジェクト概要

TaskPaper形式のタスク管理システム。`tasks.txt`を中心に優先度別タスク管理とGanttチャート生成を行う。

## 重要なファイル構成

- **`tasks.txt`**: メインのタスク管理ファイル（TaskPaper形式）
- **`kinds.txt`**: `@kind`タグで使用可能な値の定義（厳密一致必須）
- **`docs/rules.md`**: タスク記述形式の詳細ルール
- **`docs/requirement/Gantt生成スクリプト.md`**: Go CLI（Cobra）の実装要件

## タスク記述ルール

### セクション
- `P0:`, `P1:`, `P2:`, `Backlog:`, `Routines:` の5つ
- P0は最大5件に制限

### 必須タグ
- `@kind(<値>)`: `kinds.txt`から厳密一致で選択
- 期限タスク: `@due(YYYY-MM-DD)`
- 定期タスク: `@repeat(daily|weekdays|weekly|monthly)`
- **注意**: `@due`と`@repeat`は排他的（併用不可）

### 形式例
```
P0:
- タスク名 @due(2025-08-15) @kind(task) @status(doing)
Routines:
- 日次確認 @repeat(daily) @kind(ops)
```

## 開発コマンド（計画中）

### Go CLI（tp）- 未実装
```bash
# Gantt生成
tp gantt --in tasks.txt --out - --title 'Roadmap'

# バリデーション
tp validate --in tasks.txt

# ビルド
go build -o tp ./cmd/tp
```

### 現在の運用方法
- `docs/prompts.md`のプロンプトを使用してCodexに生成を依頼
- 生成物: `dashboard.md`（優先度別一覧+Gantt）、`agenda.md`（1on1用）

## バリデーション規則

1. `@kind`の値は`kinds.txt`に定義された値と厳密一致
2. `@due`は`YYYY-MM-DD`形式のみ
3. `@repeat`は`daily|weekdays|weekly|monthly`のみ
4. `@due`と`@repeat`の併用は禁止
5. `Routines:`セクションの定期タスクはGantt対象外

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