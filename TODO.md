# プロジェクト TODO

## メインタスク（dueソート機能の追加）
- [x] 要件整理（Docs/requirement 追加）
- [x] 仕様と使用法ドキュメント作成（docs/sort.md）
- [x] `tp sort` 実装（P0–P2の@due昇順ソート）
- [x] 結合テスト追加（testdata/sort, cmdテスト）
- [x] README/ops 参照追加（必要に応じて）

## 未実装タスク

### テスト関連
- [ ] `-update` フラグ対応のテストヘルパを実装（ゴールデン更新用）
- [ ] E2Eテスト: `testscript` で `tp gantt/validate` のファイルI/Oを検証

### ドキュメント整備
- [ ] README.mdにCLI使用例を追記
- [ ] docs/requirement/* と実装の差分解消
- [ ] CONTRIBUTING.mdの作成（ゴールデン更新ポリシー等）

### アーキテクチャ改善（将来課題）
- [ ] ロジックを `pkg/parse|validate|gantt` に分離し、純関数化
- [ ] 日付/ロケーションを注入可能にしてテストで固定

## 完了済みタスク

### 2025-08-15 実装完了
- ✅ tp CLIツール実装（Go + Cobra）
  - ganttサブコマンド: Mermaid Ganttチャート生成
  - validateサブコマンド: TaskPaper形式の検証
  - sortサブコマンド: @due日付順でタスクをソート
  - パーサー実装: タスク解析、kinds.txt読み込み
- ✅ テスト実装（PR #2）
  - ユニットテスト: internal/parser全関数
  - ゴールデンテスト: testdata/min, rep, invalid
  - 結合テスト: gantt/validate/sortコマンド
- ✅ CI導入: GitHub Actions claude-code-review.yml
- ✅ 改善対応: グローバル変数、エラー検証、テストデータのメンテナンス性
- ✅ Taskfile統合: sort/sort-previewタスク追加
