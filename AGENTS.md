# Repository Guidelines

## プロジェクト構成とモジュール
- ルート: `tasks.txt`（唯一のタスクリスト）、生成物の `dashboard.md` / `agenda.md`、運用概要の `README.md`。
- `docs/`: 運用手順（`ops.md`）、エージェント用プロンプト（`prompts.md`）、タスク形式と検証ルール（`rulrs.md`）。形式/検証の正は `rulrs.md`。

## ビルド・テスト・開発コマンド
- `make dashboard`: `tasks.txt` を解析し、P0–P2の一覧と `@due` 付きのみのMermaidガントを `dashboard.md` に生成。
- `make agenda`: 1on1向けに `agenda.md` を生成（Top P0、期限超過、7日以内期限、Blocked）。
- `make apply`: 会議メモの反映を自動化（`@status(done)` 付与や並び替え）。
- `make validate`: `docs/rulrs.md` に基づき `tasks.txt` を検証。違反があればCIで失敗。
補足: Makefile が無い場合は、CIの等価スクリプトを使うか `docs/prompts.md` のプロンプトを直接実行してください。

## コーディング規約・命名
- Markdown: ATX見出し（`#`）、簡潔なセクション、約100桁で改行。ファイル名は小文字kebab-case（例: `ops.md`）。
- タスク形式: `P0:`,`P1:`,`P2:`,`Backlog:` 配下に1行1タスク。必須タグは `@due(YYYY-MM-DD)` と `@kind(<kind>)`。任意: `@status(ready|doing|blocked|done)`, `@src(...)`, `@owner(...)`。
- 運用: `P0` は最大5件。完了は削除せず `@status(done)` を付けて `P2` 末尾へ移動。

## テスト方針
- `make validate` をローカル/PRで実行し必ず通過させる。違反例: `@due`/`@kind` 欠落、日付形式不正、セクション外のタスク行。
- ルール変更時は `docs/rulrs.md` を更新し、例を追加。ワークフローが変わる場合は `docs/ops.md` も更新。

## コミット・PRガイドライン
- Conventional Commits を採用: `feat:`, `fix:`, `docs:`, `chore:`（scope任意）。例: `feat: agenda に blocked セクションを追加`。
- PR: 目的の明確な説明、関連Issueのリンク、`tasks.txt`/生成物のBefore-Afterを添付。`make validate` を通し、CI生成物があればArtifactsを添付。

## エージェント向け指示
- `docs/prompts.md` に厳密に従う。新規ファイル/タグを勝手に増やさない。見出しとタグ表記を厳格に保持し、変更は最小・原子的・可逆にする。

## コーデックス限定ルール
- 最終回答は必ず日本語で記述する（要約や結果も含む）。
- 1回のやり取りにつきコミットは1回のみ。変更は原子的にまとめ、追従修正は次回のやり取りで行う（コミットメッセージは Conventional Commits に従う）。
