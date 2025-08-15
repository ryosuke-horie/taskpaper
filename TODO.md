# プロジェクト TODO

## 実装済みタスク
- [x] TUIモードの初期実装（Issue #24 - PR #25）
  - [x] Bubbletea/Bubblesでの基本UIフレームワーク
  - [x] tasks.txt表示エリア（上部25行・読み取り専用）
  - [x] 自然言語入力エリア（下部1行・bubbles/textarea使用）
    - Enter=送信
  - [x] Claude連携（`claude -p`コマンド使用）
    - exec.Commandで`claude -p`を実行するシンプルな実装
    - 複雑なAPI連携は不要、ローカルの認証済みclaudeコマンドを使用
    - ベースプロンプト＋ユーザー入力でtasks.txt編集を指示
    - 保存前検証なし（即保存）
  - [x] ファイル監視とリアルタイム更新（fsnotify）
  - [x] スラッシュコマンド（/exit, /reset）
    - /exit: TUI終了
    - /reset: tasks.txt再読み込み
  - [x] 環境設定
    - tasks.txtはリポジトリ直下固定
    - 色付けなし、確認ダイアログなし
    - ステータスバー1行でローディング表示
  - [x] ローディングスピナー（処理中の視覚的フィードバック）
  - [x] 単体テストの実装

## 未実装タスク（今後の改善）
- [ ] スラッシュコマンドのサジェスト機能（Issue #27）
- [ ] Shift+Enter対応（複数行入力）（Issue #28）
- [ ] macOS + fish以外の環境対応
