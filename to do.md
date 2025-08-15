# プロジェクト保守 TODO（Markdown）

このファイルは本プロジェクト固有のメンテナンス作業のみを管理します。
- プロダクトや日常タスクは `tasks.txt`（TaskPaper風）で管理します。
- 同内容をプレーンテキストとして `to do.txt` にもミラーします。

## 未完了
- [ ] バリデーション実装: `scripts/validate.mjs` で `kinds.txt` を読み、`@kind` を厳密一致で検査
- [ ] Makefile 追加: `dashboard` / `agenda` / `validate` ターゲット
- [ ] CI 追加: PR 時に `make validate` を実行
- [ ] README/AGENTS 更新: TODO 管理方針と `kinds.txt` の役割を追記
- [ ] `docs/rules.md` 拡充: 例・エッジケースの追加
- [ ] 生成スクリプト: `scripts/build-dashboard.mjs` / `scripts/build-agenda.mjs`
- [ ] PR テンプレート追加: 概要・関連Issue・生成物の Before/After を必須化

## メモ
- このファイルは Markdown のチェックボックス形式（`- [ ]`）で統一します。
- 完了した項目は `- [x]` に変更し、ファイル末尾に「完了」に移動します。

## 完了
（なし）

