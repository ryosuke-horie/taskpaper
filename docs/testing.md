# テストガイド

## テスト構成

本プロジェクトでは以下のテスト種別を使用しています：

### ユニットテスト
- **対象**: `internal/parser`などの内部パッケージ
- **実行**: `go test ./internal/...`

### 統合テスト
- **対象**: `cmd/tp/cmd`のコマンド実装
- **実行**: `go test ./cmd/tp/cmd`

### E2Eテスト
- **フレームワーク**: `testscript`
- **対象**: CLIツール全体の動作
- **実行**: `go test ./cmd/tp -run TestE2E`

## ゴールデンファイルテスト

期待値との比較を行うテストで、`internal/testhelper`パッケージを使用します。

### 基本的な使い方

```go
import "github.com/r-horie/taskpaper/internal/testhelper"

func TestSomething(t *testing.T) {
    // 実際の出力を生成
    output := generateOutput()
    
    // ゴールデンファイルと比較
    testhelper.CompareStringWithGolden(t, "testdata/expected.txt", output)
}
```

### ゴールデンファイルの更新

テストの期待値を更新する場合、`-update`フラグを使用します：

```bash
# 特定のテストのゴールデンファイルを更新
go test ./cmd/tp/cmd -run TestGanttCommand -update

# すべてのゴールデンファイルを更新
go test ./... -update

# Taskfileを使用
task test:update
```

## Taskfileコマンド

開発効率を上げるため、以下のTaskfileコマンドが用意されています：

| コマンド | 説明 |
|---------|------|
| `task test` | すべてのテストを実行 |
| `task test:unit` | ユニットテストのみ実行 |
| `task test:e2e` | E2Eテストのみ実行 |
| `task test:verbose` | 詳細出力付きでテスト実行 |
| `task test:update` | ゴールデンファイルを更新 |
| `task fmt` | コードをフォーマット |
| `task lint` | Lintチェック実行 |

## CI/CD

GitHub Actionsで以下のチェックが自動実行されます：

1. **ユニットテスト**: `go test ./...`
2. **E2Eテスト**: `testscript`ベースの統合テスト
3. **Lint**: `golangci-lint`によるコード品質チェック
4. **フォーマット**: `gofmt`による書式チェック

### CI失敗時の対処

#### フォーマットエラー
```bash
# ローカルでフォーマットを修正
task fmt
```

#### Lintエラー
```bash
# Lintチェックを実行して問題を確認
task lint
```

#### テスト失敗
```bash
# 失敗しているテストを確認
go test -v ./... 

# ゴールデンファイルの不一致の場合
task test:update
```

## テスト作成のベストプラクティス

1. **テーブル駆動テスト**を使用する
2. **ゴールデンファイル**は`testdata/`ディレクトリに配置
3. **E2Eテスト**では`TZ=UTC`で時刻を固定
4. **一時ファイル**は`t.TempDir()`を使用して管理