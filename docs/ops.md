# 運用フロー

## 週次
1. 金曜：`tasks.txt` を編集（P0<=5件に絞る／期限更新）
2. `make dashboard` → `dashboard.md`（優先度別一覧＋ガント）生成
3. `make agenda` → `agenda.md`（1on1用アジェンダ）生成
4. 1on1後：`make apply`（Codexに更新指示→`tasks.txt`へ反映PR）

## 生成物仕様
- `dashboard.md`
  - セクション：P0/P1/P2
  - Mermaid Gantt：`@due` があるタスクのみ（Backlog/Routinesは対象外）
- `agenda.md`
  - Top P0（最大5）／期限超過／7日以内期限／Blocked の順

## CI（任意）
- PR時：`make validate` を実行し、ルール違反なら失敗させる
- `main` の更新時：`make dashboard` を実行し、成果物を Artifacts として添付

## 拡張ポリシー
- @kind を増やす場合：PRで定義と利用例、影響範囲を記述
- 任意タグは自由だが、**必須タグは増やさない**（運用コスト増を避ける）
