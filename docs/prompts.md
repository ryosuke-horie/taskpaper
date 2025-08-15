# Codex Prompts

## 1) ダッシュボード生成
「以下の `tasks.txt` を解析し、P0/P1/P2ごとの箇条書きと、@due を持つタスクのみで Mermaid ガントを作って `dashboard.md` を出力してください。Backlogはガント対象外。@status(blocked) はリスト内で明示。」

## 2) アジェンダ生成
「`tasks.txt` から `agenda.md` を生成。構成は (1)Top P0（最大5件）(2)期限超過 (3)7日以内期限 (4)Blocked (5)意思決定が必要そうな項目（@kind が mgmt/ops のP0/P1）」

## 3) 会議後の反映
「この議事メモを反映して `tasks.txt` を更新。P0を最新の5件に保ち、必要に応じて期限を更新し、完了は削除せず `@status(done)` を付与しP2の末尾へ移動。」

## 4) バリデーションレポート
「`tasks.txt` をルール（docs/rules.md）で検証し、違反行を一覧化。修正パッチ案を提示。」
