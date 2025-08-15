# E2Eテストガイド

## 概要
本プロジェクトでは、`testscript`を使用したEnd-to-Endテストにより、`tp` CLIツールの基本機能を検証しています。

## テスト環境
- **言語**: Go 1.23以上
- **フレームワーク**: [testscript](https://github.com/rogpeppe/go-internal/testscript)
- **タイムゾーン**: `TZ=UTC`固定（再現性確保）

## テストケース

### 1. gantt/最小ケース (`gantt_min.txt`)
**目的**: Ganttチャート生成機能の基本動作を検証

**検証内容**:
- 入力: `min/tasks.txt`, `min/kinds.txt`
- コマンド: `tp gantt --in min/tasks.txt --out out.mmd --title Test`
- 期待結果: 生成された`out.mmd`が`min/want.mmd`と完全一致

### 2. validate/正常系 (`validate_normal.txt`)
**目的**: 正しい形式のタスクファイルのバリデーション成功を確認

**検証内容**:
- 入力: `rep/tasks.txt`, `rep/kinds.txt`
- コマンド: `tp validate --in rep/tasks.txt`
- 期待結果: 終了コード0、成功メッセージ出力

### 3. validate/違反ケース (`validate_invalid.txt`)
**目的**: 形式エラーの検出とエラーメッセージ出力を確認

**検証内容**:
- 入力: `invalid/tasks.txt`, `invalid/kinds.txt`
- コマンド: `tp validate --in invalid/tasks.txt`
- 期待結果: 非0終了、エラー詳細の出力

## ディレクトリ構造
```
cmd/tp/
├── e2e_test.go           # testscriptのセットアップ
├── testdata/
│   ├── gantt_min.txt     # Ganttテストスクリプト
│   ├── validate_normal.txt
│   ├── validate_invalid.txt
│   ├── min/              # 最小テストデータ
│   │   ├── tasks.txt
│   │   ├── kinds.txt
│   │   └── want.mmd
│   ├── rep/              # 正常系データ
│   │   ├── tasks.txt
│   │   └── kinds.txt
│   └── invalid/          # エラーケース
│       ├── tasks.txt
│       ├── kinds.txt
│       └── want.txt
```

## 実行方法

### 基本実行
```bash
# すべてのE2Eテストを実行
task test:e2e

# または直接実行
TZ=UTC go test -v ./cmd/tp -run TestE2E
```

### 特定のテストケースのみ実行
```bash
# Ganttテストのみ
TZ=UTC go test -v ./cmd/tp -run TestE2E/gantt_min

# Validateテストのみ
TZ=UTC go test -v ./cmd/tp -run "TestE2E/validate_*"
```

### デバッグモード
```bash
# testscriptの作業ディレクトリを保持
TZ=UTC go test -v ./cmd/tp -run TestE2E -testscript.work
```

## テストスクリプトの書き方

### 基本構文
```
env TZ=UTC                    # 環境変数設定
exec tp validate --in file    # コマンド実行
stdout 'expected output'       # 標準出力の検証
stderr 'expected error'        # 標準エラー出力の検証
! exec tp validate            # エラー終了を期待
cmp file1 file2               # ファイル比較
```

### 新しいテストケースの追加
1. `testdata/`に新しい`.txt`ファイルを作成
2. テストデータを`--`セクションで定義
3. `exec`でコマンドを実行
4. 出力を検証

例:
```
# 新機能のテスト
exec tp newfeature --in input.txt
stdout 'Success'

-- input.txt --
テストデータ内容
```

## トラブルシューティング

### テストが失敗する場合
1. タイムゾーンが`UTC`に設定されているか確認
2. `kinds.txt`がテスト環境に正しくコピーされているか確認
3. 期待される出力と実際の出力の差分を確認

### デバッグ方法
```bash
# 作業ディレクトリを保持して詳細を確認
TZ=UTC go test -v ./cmd/tp -run TestE2E -testscript.work

# 生成されたディレクトリを確認
ls -la /tmp/TestE2E*/001/
```

## CI/CD統合
GitHub Actionsなどでの実行例:
```yaml
- name: Run E2E tests
  env:
    TZ: UTC
  run: go test -v ./cmd/tp -run TestE2E
```

## 今後の拡張
- ゴールデンファイルの自動更新機能（`-update`フラグ）
- パフォーマンステスト
- 並行実行テスト
- 環境依存のテスト隔離

