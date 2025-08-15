# Private Scope実装 TODO

## Phase 1: CLIサブコマンド実装

### work サブコマンド
- [ ] `cmd/tp/cmd/work.go` 作成
- [ ] validate, gantt, sort を work サブコマンドに接続
- [ ] デフォルトパス: `./tasks.txt`, `./kinds.txt`

### private サブコマンド
- [ ] `cmd/tp/cmd/private.go` 作成
- [ ] validate, gantt, sort を private サブコマンドに接続
- [ ] デフォルトパス: `./private/tasks.txt`, `./private/kinds.txt`

### 既存ルートコマンド
- [ ] 既存コマンドは work スコープとして動作（後方互換）

## Phase 2: テスト

### 単体テスト
- [ ] work.go の単体テスト
  - [ ] パス解決のテスト
  - [ ] フラグ優先度のテスト
  - [ ] サブコマンド呼び出しテスト
- [ ] private.go の単体テスト
  - [ ] パス解決のテスト
  - [ ] フラグ優先度のテスト
  - [ ] サブコマンド呼び出しテスト

### E2Eテスト（validate, gantt, sortのみ）
- [ ] `tp private validate` 正常系
- [ ] `tp private gantt` 正常系
- [ ] `tp private sort` 正常系
- [ ] ファイル不在時のエラー確認

## Phase 3: ドキュメント更新

- [ ] README.md に work/private スコープ説明追加
- [ ] CLAUDE.md に private スコープ対応を記載

## Phase 4: Taskfile対応

- [ ] Taskfile.yml 作成
- [ ] work:validate, work:gantt, work:sort タスク定義
- [ ] private:validate, private:gantt, private:sort タスク定義