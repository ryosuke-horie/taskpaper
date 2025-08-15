# E2Eテスト要件（testscript × tp）

## 目的
- `tp` の基本機能（`gantt`/`validate`）の正常系のみを薄く検証し、
  入出力が期待どおりであることを担保する。

## スコープ
- 対象: `tp gantt`, `tp validate`
- 非対象: 異常系/エッジケース、外部ネットワーク依存、環境差異に依存する挙動

## 前提
- 言語/環境: Go 1.23、`testscript` を使用
- タイムゾーン: `TZ=UTC` を固定（再現性確保）
- テストデータ: `testdata/<case>/{tasks.txt,kinds.txt,want.mmd,want.txt}` を利用
- 実行: `go test ./...` として結合テストから呼び出し

## 入出力と検証
- 入力: ケースごとの `tasks.txt` と `kinds.txt`
- 出力の確認:
  - `gantt`: `--out out.mmd` でファイル出力し、`want.mmd` とバイト一致で比較
  - `validate`: 標準出力の文言および終了コードを確認

## 試験項目（最小セット）
1) gantt/最小
- 入力: `testdata/min/{tasks.txt,kinds.txt}`
- 実行: `tp gantt --in tasks.txt --out out.mmd --title Test`
- 期待: 終了コード0、`out.mmd` が `want.mmd` と一致

2) validate/正常
- 入力: `testdata/rep/{tasks.txt,kinds.txt}`
- 実行: `tp validate --in tasks.txt`
- 期待: 終了コード0、成功メッセージ（検証件数含む）を出力

3) validate/違反
- 入力: `testdata/invalid/{tasks.txt,kinds.txt}`
- 実行: `tp validate --in tasks.txt`
- 期待: 非0終了、エラー一覧が `want.txt` と一致

## 実行手順（例）
- `go test ./... -run TestE2E`（testscriptのケース名で絞り込み）
- テストスクリプト例配置: `cmd/tp/testdata/d2e.txt`（将来追加）

## 判定基準
- 上記3項目がすべて満たされること
- ゴールデン差分はレビューのうえで `-update` により更新（当面は手動）

## 留意事項
- 出力比較は空白/改行含め厳密一致。
- 安定ソート（同日付は名称昇順）など既存仕様は前提とする。

