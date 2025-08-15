# タスクの期日ソート（tp sort）

- 目的: `tasks.txt` の `P0:` `P1:` `P2:` を `@due(YYYY-MM-DD)` で昇順に整列します。Backlog/Done は対象外です。

## 使い方
- 標準出力へ出す:
  - `tp sort --in tasks.txt --out -`
- ファイルへ書き出す（上書き）:
  - `tp sort --in tasks.txt --out tasks.txt`
- 対象セクションを限定する:
  - `tp sort --section P0,P1`

## 振る舞い
- `- ` 始まりのタスク行のうち、`@due(...)` を含む行のみを並べ替え対象にします。
- `@due` の無い行（規約外のタスクやメモ）は移動しません（元の位置を保持）。
- 同日付はタスク名（タグ除去後）で昇順に整列します。
- セクション見出しや空行のレイアウトは維持されます。

## 例
入力:
```
P0:
- タスクB @due(2025-08-20) @kind(task)
- タスクA @due(2025-08-18) @kind(task)

P1:
- ベータ @due(2025-08-25) @kind(task)
- アルファ @due(2025-08-25) @kind(task)
```

出力:
```
P0:
- タスクA @due(2025-08-18) @kind(task)
- タスクB @due(2025-08-20) @kind(task)

P1:
- アルファ @due(2025-08-25) @kind(task)
- ベータ @due(2025-08-25) @kind(task)
```

