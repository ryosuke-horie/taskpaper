# Private Scope実装 TODO

## Phase 1: CLIサブコマンド実装 ✅

### work サブコマンド
- [x] `cmd/tp/cmd/work.go` 作成
- [x] validate, gantt, sort を work サブコマンドに接続
- [x] デフォルトパス: `./tasks.txt`, `./kinds.txt`

### private サブコマンド
- [x] `cmd/tp/cmd/private.go` 作成
- [x] validate, gantt, sort を private サブコマンドに接続
- [x] デフォルトパス: `./private/tasks.txt`, `./private/kinds.txt`

### 既存ルートコマンド
- [x] 既存コマンドは work スコープとして動作（後方互換）

## Phase 2: テスト ✅

### 単体テスト
- [x] work.go の単体テスト
  - [x] パス解決のテスト
  - [x] フラグ優先度のテスト
  - [x] サブコマンド呼び出しテスト
- [x] private.go の単体テスト
  - [x] パス解決のテスト
  - [x] フラグ優先度のテスト
  - [x] サブコマンド呼び出しテスト

### E2Eテスト（validate, gantt, sortのみ）
- [x] `tp private validate` 正常系
- [x] `tp private gantt` 正常系
- [x] `tp private sort` 正常系
- [x] ファイル不在時のエラー確認

## Phase 3: ドキュメント更新 ✅

- [x] README.md に work/private スコープ説明追加
- [x] CLAUDE.md に private スコープ対応を記載

## Phase 4: Taskfile対応 ✅

- [x] Taskfile.yml 作成
- [x] work:validate, work:gantt, work:sort タスク定義
- [x] private:validate, private:gantt, private:sort タスク定義