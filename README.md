# taskpaper

このリポジトリは、TaskPaper風の `tasks.txt` をソース・オブ・トゥルースとして、ダッシュボード（優先度別一覧＋Gantt）と1on1用アジェンダを運用するための最小構成です。

## プロジェクト構成
- `tasks.txt`: タスク一覧（P0/P1/P2/Backlog、各行に `@due(YYYY-MM-DD)` と `@kind(K)`）
- `dashboard.md`, `agenda.md`: 生成物（.gitignore 済み）
- `kinds.txt`: `@kind` の正規集合
- `AGENTS.md`: コントリビュータ向けガイド
- `agent.md`: 企画・目的・運用ルール
- `docs/ops.md`: 週次運用と生成物仕様
- `docs/rules.md`: タスク形式と検証ルール
- `docs/requirement/Gantt生成スクリプト.md`: Go(Cobra) CLI の要件
- `to do.md` / `to do.txt`: プロジェクト保守用のTODO（バリデータ/CI等）

## 使い方（現状）
1) `tasks.txt` を編集（P0は最大5件、必須タグを満たす）
2) `docs/prompts.md` のプロンプトを使って Codex に以下を依頼
   - ダッシュボード生成 → `dashboard.md`
   - アジェンダ生成 → `agenda.md`
3) 1on1後は変更点を `tasks.txt` に反映（完了は `@status(done)` 付与し P2 末尾）
4) バリデーションは当面「バリデーションレポート」プロンプトを使用

## CLIツール（Go 1.23 + Cobra）

### コマンド一覧
- サブコマンド `gantt`/`validate`/`sort` を持つCLI（`tp`）で生成・検証・ソートを実行
  - `tp gantt`: Ganttチャート生成
  - `tp validate`: タスク形式の検証
  - `tp sort`: @due日付順でタスクをソート
- Taskfile/Makefile から各コマンドをラップ可能

### ビルドと実行
```bash
# ビルド
task build
# または
go build -o tp ./cmd/tp

# 実行例
./tp validate --in tasks.txt
./tp gantt --in tasks.txt --out gantt.md --title "Roadmap"
./tp sort --in tasks.txt --out tasks.txt
```

## テスト

### テストの実行
```bash
# すべてのテストを実行
task test

# ユニットテストのみ
task test:unit

# E2Eテストのみ（testscriptベース）
task test:e2e

# 詳細な出力付き
task test:verbose

# E2Eテストをウォッチモード で実行
task test:e2e:watch
```

### E2Eテスト概要
`testscript`を使用した統合テストにより、以下を検証:
- **gantt/最小ケース**: Mermaid形式のGanttチャート生成
- **validate/正常系**: 正しい形式のタスクファイルのバリデーション
- **validate/違反ケース**: 形式エラーの検出とエラーメッセージ

テストデータは `cmd/tp/testdata/` に配置されており、`TZ=UTC`で再現性を確保

## ルールと約束
- 形式: `docs/rules.md`、`@kind` 値は `kinds.txt` に厳密一致
- 生成物は Git 管理外（`.gitignore` 済み）
- コミット: Conventional Commits を推奨（例: `docs: README を更新`）

詳細は `AGENTS.md` と `docs/ops.md` を参照してください。
