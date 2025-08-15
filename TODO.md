# プロジェクト保守 TODO（Markdown）

このファイルは本プロジェクト固有のメンテナンス作業のみを管理します。
- プロダクトや日常タスクは `tasks.txt`（TaskPaper風）で管理します。

## 未完了
- [ ] READMEにフロー図をMermaidで記述
- [ ] READMEにコマンド一覧を記載
- [ ] READMEにどんなプロジェクトか記載
- [ ] dueで並びかえするスクリプトを実装
- [ ] README/AGENTS 更新: TODO 管理方針と `kinds.txt` の役割を追記
- [ ] `docs/rules.md` 拡充: 例・エッジケースの追加
- [ ] 生成スクリプト: `scripts/build-dashboard.mjs` / `scripts/build-agenda.mjs`

## メモ
- このファイルは Markdown のチェックボックス形式（`- [ ]`）で統一します。
- 完了した項目は `- [x]` に変更し、ファイル末尾に「完了」に移動します。

## 完了
- [x] Gantt生成スクリプト実装: Go + Cobraで `tp` CLIツールを実装（`tp gantt`と`tp validate`サブコマンド）
- [x] バリデーション実装: `tp validate` コマンドで `kinds.txt` を読み、`@kind` を厳密一致で検査
