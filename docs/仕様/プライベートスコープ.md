# プライベートスコープ（work/private）対応 仕様

## 目的
- 単一リポジトリ内で「仕事用（work）」と「プライベート（private）」を厳密に分離して運用する。
- 既存の後方互換（既定=work）を保ちながら、`private` スコープを追加する。

## 前提・方針
- 既定スコープは `work`（何も指定しない既存コマンドは従来どおり root を参照）。
- 混在禁止・合算禁止（スコープのマージ/横断ビューは非採用）。
- フォールバック禁止（各スコープ直下に `tasks.txt` と `kinds.txt` が必須）。
- ドキュメント/プロンプトの簡素化を優先し、運用フロー変更は最小限。

## ディレクトリ構成
```
.
├── tasks.txt         # work スコープのタスク
├── kinds.txt         # work スコープの kinds 集合
└── private/
    ├── tasks.txt     # private スコープのタスク（必須）
    └── kinds.txt     # private スコープの kinds 集合（必須）
```

## CLI 設計

### ルート互換（既存維持）
- `tp validate|gantt|sort|tui` は既定で `work` スコープとして動作。
- 既存の `--in`/`--out` 等のフラグ仕様は不変。

### スコープ選択サブコマンド（新設）
- 形式: `tp work <subcmd> [flags]` / `tp private <subcmd> [flags]`
- `<subcmd>` は既存機能を利用（例: `validate`, `gantt`, `sort`, `tui`）。
- スコープによりデフォルトの参照先が固定される。
  - `tp work <subcmd>`: `--in ./tasks.txt`, `--kinds ./kinds.txt`
  - `tp private <subcmd>`: `--in ./private/tasks.txt`, `--kinds ./private/kinds.txt`

### パス解決・フラグ
- 明示的に `--in`/`--kinds` を指定した場合はその値を優先する（省略時のみスコープ既定値）。
- 自動フォールバックは行わない（見つからなければ即エラー）。

### エラーポリシー（厳格）
- 選択スコープに `tasks.txt` または `kinds.txt` が存在しなければ非0終了。
- 他スコープのファイルを暗黙参照しない。

## TUI 起動
- 分離起動のみをサポート（アプリ内スコープ切替は非対応）。
- 呼び出し例: `tp work tui` / `tp private tui`
- 起動スコープのタスクのみを対象に動作する。

## Taskfile 統合（例）
```yaml
version: '3'
tasks:
  work:validate:
    cmds: ["./tp work validate"]
  work:gantt:
    cmds: ["./tp work gantt --in tasks.txt --out - --title 'Work Roadmap'"]
  work:sort:
    cmds: ["./tp work sort --in tasks.txt --out tasks.txt"]

  private:validate:
    cmds: ["./tp private validate"]
  private:gantt:
    cmds: ["./tp private gantt --in private/tasks.txt --out private/gantt.md --title 'Private'"]
  private:sort:
    cmds: ["./tp private sort --in private/tasks.txt --out private/tasks.txt"]
```

## テスト要件（差分）
- E2E/結合テストに `private` スコープの最低1ケースを追加。
  - 存在チェック: `private/tasks.txt` と `private/kinds.txt` が無い場合に非0終了。
  - 正常系: `tp private validate` が `work` と独立に成功すること。
- 既存の `work` ケースは回帰確認のみ（挙動変更なし）。

## 非採用事項（現時点）
- `--scope all` やスコープ合算ビューの提供。
- スコープ自動検出/フォールバック/暗黙参照。
- TUI 内のスコープ切替。

## 移行（最小手順）
1) `private/` ディレクトリを作成し、`tasks.txt` と `kinds.txt` を配置。
2) `tp private validate` で形式確認。
3) 必要に応じて Taskfile に `private:*` タスクを追加。

