# taskpaper

TaskPaper形式のタスク管理システム。`tasks.txt`をソース・オブ・トゥルースとして、優先度別タスク管理とGanttチャート生成を行うCLIツールを提供します。

GitHub Actionsによる自動レビュー機能も備えています。

## 特徴

- ✅ TaskPaper形式による直感的なタスク管理
- 📊 Mermaid形式のGanttチャート自動生成
- 🔍 タスク形式の厳密なバリデーション
- 📅 優先度別タスク管理（P0/P1/P2/Backlog）
- 🚀 Go製の高速CLIツール

## インストール

### Go installを使用
```bash
go install github.com/ryosuke-horie/taskpaper/cmd/tp@latest
```

### ソースからビルド
```bash
# リポジトリをクローン
git clone https://github.com/ryosuke-horie/taskpaper.git
cd taskpaper

# ビルド
go build -o tp ./cmd/tp
# または Taskfileを使用
task build
```

## 使い方

### 基本コマンド（workスコープ）

デフォルトではworkスコープ（ルートディレクトリの`tasks.txt`）を使用します：

```bash
# tasks.txtの形式を検証
tp validate --in tasks.txt

# 別のファイルを検証
tp validate --in my-tasks.txt
```

### work/privateスコープ分離

仕事用とプライベート用のタスクを分離して管理できます：

```bash
# workスコープ（デフォルト）
tp work validate               # ./tasks.txtを検証
tp work gantt --out -          # workタスクのGanttチャート生成
tp work sort                   # workタスクをソート

# privateスコープ
tp private validate             # ./private/tasks.txtを検証
tp private gantt --out -        # privateタスクのGanttチャート生成
tp private sort                 # privateタスクをソート
```

### Ganttチャート生成
```bash
# 標準出力に出力
tp gantt --in tasks.txt --out - --title "My Roadmap"

# ファイルに出力
tp gantt --in tasks.txt --out gantt.md --title "Project Timeline"

# タイトルなしで生成
tp gantt --in tasks.txt --out gantt.md
```

### タスクのソート
```bash
# @due日付順でソート（ファイルを直接更新）
tp sort --in tasks.txt --out tasks.txt

# 別ファイルに出力
tp sort --in tasks.txt --out sorted-tasks.txt
```

## TaskPaper形式

### 基本構造
```
P0:
- 最重要タスク @due(2025-08-20) @kind(task) @status(doing)
- 別の重要タスク @due(2025-08-25) @kind(task)

P1:
- 重要タスク @due(2025-08-30) @kind(milestone)

P2:
- 通常タスク @due(2025-09-01) @kind(task)

Backlog:
- 将来のタスク @due(2025-10-01) @kind(idea)

Done:
- 完了タスク @due(2025-08-10) @kind(task) @status(done)
```

### セクション
- **P0**: 最優先タスク（最大5件）
- **P1**: 重要タスク
- **P2**: 通常タスク
- **Backlog**: 将来のタスク
- **Done**: 完了済みタスク

### 必須タグ
- `@due(YYYY-MM-DD)`: 期限日（必須）
- `@kind(<値>)`: タスク種別（必須、kinds.txtから選択）

### オプションタグ
- `@status(doing|done)`: タスク状態
- その他、自由にタグを追加可能

### kinds.txtの管理
`kinds.txt`ファイルに利用可能な`@kind`の値を定義:
```
task
milestone
idea
bug
feature
```

## テスト

### テストの実行
```bash
# すべてのテストを実行
task test

# ユニットテストのみ
task test:unit

# E2Eテストのみ（testscriptベース）
task test:e2e

# 詳細な出力付き
task test:verbose

# E2Eテストをウォッチモード で実行
task test:e2e:watch

# ゴールデンファイルを更新（テストの期待値を更新）
task test:update

# コードのフォーマット
task fmt

# Lintチェック（フォーマット + golangci-lint）
task lint
```

### E2Eテスト概要
`testscript`を使用した統合テストにより、以下を検証:
- **gantt/最小ケース**: Mermaid形式のGanttチャート生成
- **validate/正常系**: 正しい形式のタスクファイルのバリデーション
- **validate/違反ケース**: 形式エラーの検出とエラーメッセージ

テストデータは `cmd/tp/testdata/` に配置されており、`TZ=UTC`で再現性を確保

## 開発

### Taskfileの使用

プロジェクトでは[Task](https://taskfile.dev/)を使用して開発タスクを管理:

```bash
# ビルド
task build

# テスト実行
task test

# 静的解析
task lint

# フォーマット
task fmt

# 利用可能なタスク一覧
task --list
```

### プロジェクト構成

```
.
├── cmd/tp/          # CLIエントリーポイント
├── internal/        # 内部パッケージ
│   ├── gantt/      # Ganttチャート生成
│   ├── parser/     # TaskPaperパーサー
│   ├── sorter/     # タスクソート
│   └── validator/  # バリデーション
├── tasks.txt        # タスク管理ファイル
├── kinds.txt        # @kind定義
├── docs/           # ドキュメント
│   ├── rules.md    # タスク記述ルール
│   └── requirement/ # 実装要件
└── Taskfile.yml     # Task定義
```

## ドキュメント

- 全体像・目次: `docs/README.md`（本プロジェクトのドキュメント構成と参照先）
- [タスク記述ルール](docs/開発ルール/ルール.md)
- [運用ガイド](docs/運用/運用.md)
- [CLI仕様（Gantt）](docs/仕様/Gantt生成スクリプト.md)
