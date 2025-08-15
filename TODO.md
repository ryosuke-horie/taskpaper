# プロジェクト TODO

## メインタスク
- [ ] E2Eテスト: `testscript` で `tp gantt/validate` のファイルI/Oを検証

## 未実装タスク

### テスト関連
- [ ] `-update` フラグ対応のテストヘルパを実装（ゴールデン更新用）

### ドキュメント整備
- [ ] README.mdにCLI使用例を追記
- [ ] docs/requirement/* と実装の差分解消
- [ ] CONTRIBUTING.mdの作成（ゴールデン更新ポリシー等）

### アーキテクチャ改善（将来課題）
- [ ] ロジックを `pkg/parse|validate|gantt` に分離し、純関数化
- [ ] 日付/ロケーションを注入可能にしてテストで固定
