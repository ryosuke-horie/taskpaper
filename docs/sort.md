# タスクの期日ソート（tp sort）

- 目的: `tasks.txt` の各セクション内のタスクを `@due(YYYY-MM-DD)` で昇順に整列します。

## 使い方
- 標準出力へ出す:
  - `tp sort --in tasks.txt --out -`
- ファイルへ書き出す（上書き）:
  - `tp sort --in tasks.txt --out tasks.txt`

## 振る舞い
- 各セクション（P0, P1, P2, Backlog, Done）内でタスクを `@due` 日付順にソートします。
- `@due` タグがあるタスクを優先的に日付順で配置します。
- `@due` タグがないタスクは、`@due` タグがあるタスクの後に配置されます。
- 同日付のタスクはタスク名（タグ除去後）で昇順に整列します。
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

