# テスト実装 TODO（Go 1.23 + Cobra）

このリポジトリのテストは「振る舞いの仕様」を表現し、更新で壊れていないかを検知することを目的とする。詳細方針は `docs/requirement/テスト要件.md` を参照。

## 準備
- [ ] テスト依存導入: `go-cmp`（差分表示）、`testscript`（任意のE2E）を `go.mod` に追加
- [ ] ルートに `testdata/` 作成（最小/代表/不正ケースのサブディレクトリ）
- [ ] `testdata/common/kinds.txt` を用意し、各ケースで流用
- [ ] `TZ=UTC` をテスト時に固定（`t.Setenv("TZ","UTC")`）

## ドメインのユニットテスト（小さな関数）
- [ ] `pkg/parse`: `parseTaskLine`（正常/空行/コメント/長文）、`parseTags`
- [ ] `pkg/validate`: `ValidateTask`（@due 形式、@kind 厳密一致、セクション範囲、エラーメッセージ）
- [ ] `pkg/gantt`: `statusToMarker`（doing/done/blocked/未指定）、`renderMermaidLine`、`stableSort`

## ゴールデン（スナップショット）テスト
- [ ] ケース最小: `testdata/min/{tasks.txt,kinds.txt,want.mmd}`（P0/P1/P2 の基本）
- [ ] ケース代表: `testdata/rep/{tasks.txt,kinds.txt,want.mmd}`（status装飾/同日並び順）
- [ ] ケース不正: `testdata/invalid/{tasks.txt,kinds.txt,want.txt}`（validateの出力）
- [ ] `-update` フラグ対応のテストヘルパを実装（ゴールデン更新用）

## Cobra 結合テスト
- [ ] ルートCmd公開: `NewRootCmd()` をテストから呼べるようにする
- [ ] `gantt` サブコマンド: `SetArgs(["gantt","--in",...])` → stdout を `want.mmd` と比較
- [ ] `validate` サブコマンド: 違反ありで非0終了＋メッセージ比較
- [ ] `--help`/`completion` の最低限の出力確認

## E2E（任意・後回し可）
- [ ] `go build -o tp` し、`testscript` で `tp gantt/validate` のファイルI/Oを検証

## CI/運用
- [ ] `go test ./... -race` を CI に追加（将来のCLI導入後）
- [ ] ゴールデン更新ポリシーを `CONTRIBUTING`（`AGENTS.md`）に追記（レビュー必須）

## 実装メモ/前提（テストしやすい構成）
- [ ] `cmd/tp/main.go` は `os.Exit` のみ、`cmd/tp/cmd/*.go` に `RunE`
- [ ] ロジックは `pkg/parse|validate|gantt` に分離し、`io.Reader/Writer` を受け取る純関数化
- [ ] 日付/ロケーションは注入可能にしてテストで固定
