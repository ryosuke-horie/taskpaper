# エージェント仕様（企画・目的・要求）

## 目的
- `tasks.txt` をソース・オブ・トゥルースとして運用し、`dashboard.md` / `agenda.md` を生成して意思決定と進行管理を支援する。

## 成果物
- `dashboard.md`: P0–P2 の一覧＋ `@due` 付きのみの Gantt。
- `agenda.md`: 1on1 向けのアジェンダ（Top P0、期限超過、7日以内、Blocked）。

## 運用ルール
- `@kind` はルートの `kinds.txt` の集合のみを使用（追加・変更は PR）。
- 本プロジェクト固有のメンテナンス作業は Markdown の TODO 形式で管理する。
  - 管理場所: ルートの `to do.md`（Markdown）。同内容を `to do.txt` にミラー。
  - 形式: `- [ ] タイトル`／完了時は `- [x]` とし、末尾「完了」へ移動。
  - スコープ: バリデータ実装、Make/CI セットアップ、ドキュメント更新などの「プロジェクトの整備」タスク。
- 一回のやり取りにつきコミットは1回。最終回答は必ず日本語。

## 生成・反映
- 生成は `docs/prompts.md` のプロンプトを使用（Makefile が無い間）。
- 会議後の反映は `make apply`（存在する場合）またはプロンプトで `tasks.txt` を更新。

## 将来拡張
- `scripts/validate.mjs`: `kinds.txt` を読み取り、`@kind` の厳密一致などを検証。
- `scripts/build-*.mjs`: ダッシュボード／アジェンダの生成を自動化。
