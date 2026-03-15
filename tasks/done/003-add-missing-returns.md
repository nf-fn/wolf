# 003: `ProcessNightActions` / `ProcessDayActions` の missing return を解消

## 背景
`game/game.go` の以下関数が `tea.Cmd` を返すシグネチャなのに、末尾で `return` していない。
- `func (g *Game) ProcessNightActions() tea.Cmd`
- `func (g *Game) ProcessDayActions() tea.Cmd`

## 作業
- 関数末尾で `return nil`（または方針Bなら適切な値）を返す。

## 完了条件
- `go test ./...` で `missing return` が出ない。