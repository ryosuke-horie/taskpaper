# 運用フロー

## 週次
1. 金曜：`tasks.txt` を編集（P0<=5件に絞る／期限更新）
2. 生成（ダッシュボード）：`docs/prompts.md` の「ダッシュボード生成」プロンプトを使用して `dashboard.md` を生成（Makefile がある場合は `make dashboard`）。
3. 生成（アジェンダ）：`docs/prompts.md` の「アジェンダ生成」プロンプトを使用して `agenda.md` を生成（Makefile がある場合は `make agenda`）。
4. 1on1後：`docs/prompts.md` の「会議後の反映」プロンプトで `tasks.txt` を更新（Makefile がある場合は `make apply`）。

## 生成物仕様
- `dashboard.md`
  - セクション：P0/P1/P2
  - Mermaid Gantt：`@due` があるタスクのみ（Backlogは対象外）
- `agenda.md`
  - Top P0（最大5）／期限超過／7日以内期限／Blocked の順

## CI（任意）
- 将来: CLI（Go+Cobra, `tp validate`/`tp gantt`）を導入後に、PR時の `tp validate` 実行と、`main` 更新時の `tp gantt` 生成をArtifacts添付として設定

## 拡張ポリシー
- @kind を増やす場合：PRで定義と利用例、影響範囲を記述
- 任意タグは自由だが、**必須タグは増やさない**（運用コスト増を避ける）
