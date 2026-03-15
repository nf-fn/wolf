# 001: game パッケージの tea 依存方針を決める

## 背景
`game/game.go` が `tea.Cmd` を返す設計になっているが、現状 `game` パッケージは Bubble Tea (`github.com/charmbracelet/bubbletea`) を import しておらず、また呼び出し側（`main.go`）も戻り値の `tea.Cmd` を活用していない。

## 現状観測
- `go test ./...` が `game/game.go` の `tea` 未定義で失敗。
- `game.Game` は UI（Bubble Tea）のコマンド概念を返すAPIになっており、ドメイン層がUI層に引っ張られている。

## 決めること（どちらか）
A. `game` は Bubble Tea に依存してよい：`tea` を import し、`Process*`/`AdvancePhase` は `tea.Cmd` を返し続ける。
B. `game` は UI 非依存にする：`tea.Cmd` を排し、`Process*`/`AdvancePhase` は `error`/イベント列/enum など UI 非依存の情報を返す。

## 完了条件
- 方針（A or B）が明文化され、次タスク（コンパイル修正）の実装方針が確定している。