# 002: `game/game.go` の `tea` 未定義を解消する

## 背景
`game/game.go` で `tea.Cmd` を参照しているが import が無く、ビルド/テストが落ちる。

## 作業
- タスク001の方針に従って、
  - 方針A: `import tea "github.com/charmbracelet/bubbletea"` を追加
  - 方針B: `tea.Cmd` を使わない形にシグネチャと呼び出し側を変更

## 完了条件
- `go test ./...` を実行したときに、`undefined: tea` エラーが出ない。