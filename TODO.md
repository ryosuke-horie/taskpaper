# プロジェクト TODO

## 未実装タスク

### テスト関連
- [ ] `TZ=UTC` をテスト時に固定（`t.Setenv("TZ","UTC")`）
- [ ] `-update` フラグ対応のテストヘルパを実装（ゴールデン更新用）
- [ ] `--help`/`completion` の最低限の出力確認
- [ ] E2Eテスト: `testscript` で `tp gantt/validate` のファイルI/Oを検証

### CLIコマンド拡張
- [ ] `version` サブコマンドの追加（`tp version`）
- [ ] `completion` サブコマンドの追加（`tp completion bash|zsh|fish|pwsh`）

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
  - パーサー実装: タスク解析、kinds.txt読み込み
- ✅ テスト実装（PR #2）
  - ユニットテスト: internal/parser全関数
  - ゴールデンテスト: testdata/min, rep, invalid
  - 結合テスト: gantt/validateコマンド
- ✅ CI導入: GitHub Actions claude-code-review.yml
- ✅ 改善対応: グローバル変数、エラー検証、テストデータのメンテナンス性