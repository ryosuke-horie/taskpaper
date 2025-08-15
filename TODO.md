# プロジェクト TODO

## 未実装タスク
- [ ] TUIモードの初期実装（Issue #24）
  - [ ] Bubbletea/Bubblesでの基本UIフレームワーク
  - [ ] tasks.txt表示エリア（上部・読み取り専用）
  - [ ] 自然言語入力エリア（下部・bubbles/textarea使用）
    - Enter=送信、Shift+Enter=改行
  - [ ] Claude連携（`claude -p`コマンド使用）
    - exec.Commandで`claude -p`を実行するシンプルな実装
    - 複雑なAPI連携は不要、ローカルの認証済みclaudeコマンドを使用
    - ベースプロンプト＋ユーザー入力でtasks.txt編集を指示
    - 保存前検証なし（即保存）
  - [ ] ファイル監視とリアルタイム更新（fsnotify）
  - [ ] スラッシュコマンド（/exit, /reset）
    - 「/」入力時にサジェスト表示
    - /exit: TUI終了
    - /reset: tasks.txt再読み込み
  - [ ] 環境設定
    - tasks.txtはリポジトリ直下固定
    - macOS + fish前提
    - 色付けなし、確認ダイアログなし
    - ステータスバー1行は許容
