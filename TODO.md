# プロジェクト TODO

## リファイメント
### E2Eテスト要件（基本動作・ファイルI/O）
- 目的: `tp` の基本機能（`gantt`/`validate`）について、正の経路のみを薄く検証し、入出力が期待通りかを確認する。
- 対象: `tp gantt`（Mermaid生成）/ `tp validate`（形式検証）。イレギュラーケースは対象外。
- 前提: `testscript` を用いて一時ワークスペース上で検証。`TZ=UTC` を固定し再現性を担保。
- 入力: `tasks.txt` と `kinds.txt` はテストケースごとに `testdata/**` から配置。
- 出力: `gantt` はファイル出力（`--out out.mmd`）をゴールデン（`want.mmd`）と比較。`validate` は終了コードと標準出力の文言/整形を確認。
- 試験項目（最小）:
  - gantt/最小: `testdata/min/{tasks.txt,kinds.txt}` → `tp gantt --title Test --out out.mmd` → `out.mmd` が `want.mmd` と一致（0終了）。
  - validate/正常: `testdata/rep/{tasks.txt,kinds.txt}` → `tp validate` が 0 終了し、成功メッセージ（件数含む）を出力。
  - validate/違反: `testdata/invalid/{tasks.txt,kinds.txt}` → 非0終了し、エラー一覧が `want.txt` と一致。

## メインタスク
- [ ] `testscript` の雛形追加（`cmd/tp`配下にスクリプト/テスト）
- [ ] gantt/最小ケースのE2E（`out.mmd` vs `want.mmd`）
- [ ] validate/正常系のE2E（0終了＋成功文言）
- [ ] validate/違反ケースのE2E（非0終了＋`want.txt`一致）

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
